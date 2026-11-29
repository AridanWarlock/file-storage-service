package poolx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"

	"filestorage/pkg/errs"
)

func TestTransactionDoesNotLeakAcrossClients(t *testing.T) {
	t.Parallel()
	writer, reader := integrationClient(t), integrationClient(t)
	table := integrationTable(t, writer, "id bigint PRIMARY KEY")
	insert := "INSERT INTO " + table + " (id) VALUES ($1)"
	selectID := "SELECT id FROM " + table
	ctx := t.Context()

	require.PanicsWithValue(t, "nested PostgreSQL transaction", func() {
		_ = writer.InTransaction(ctx, func(txCtx context.Context) error {
			_, err := writer.Exec(txCtx, insert, int64(1))
			require.NoError(t, err)

			var id int64
			require.NoError(t, writer.QueryRow(txCtx, selectID).Scan(&id))
			require.EqualValues(t, 1, id)
			require.ErrorIs(t, reader.QueryRow(txCtx, selectID).Scan(&id), pgx.ErrNoRows)

			return writer.InTransaction(txCtx, func(context.Context) error {
				t.Fatal("nested transaction callback ran")
				return nil
			})
		})
	})
	var id int64
	require.ErrorIs(t, writer.QueryRow(ctx, selectID).Scan(&id), pgx.ErrNoRows)

	err := writer.InTransaction(ctx, func(txCtx context.Context) error {
		_, err := writer.Exec(txCtx, insert, int64(1))
		return err
	})
	require.NoError(t, err)
	require.NoError(t, reader.QueryRow(ctx, selectID).Scan(&id))
	require.EqualValues(t, 1, id)
}

func TestCanceledTransactionRollsBack(t *testing.T) {
	t.Parallel()
	client := integrationClient(t)
	table := integrationTable(t, client, "id bigint PRIMARY KEY")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	err := client.InTransaction(ctx, func(txCtx context.Context) error {
		if _, err := client.Exec(txCtx, "INSERT INTO "+table+" (id) VALUES (1)"); err != nil {
			return err
		}
		cancel()
		return nil
	})
	require.ErrorIs(t, err, context.Canceled)

	var id int64
	require.ErrorIs(t, client.QueryRow(t.Context(), "SELECT id FROM "+table).Scan(&id), pgx.ErrNoRows)
}

func TestDeferredConstraintRejectsCommit(t *testing.T) {
	t.Parallel()
	client := integrationClient(t)
	table := integrationTable(t, client, "id bigint UNIQUE DEFERRABLE INITIALLY DEFERRED")

	err := client.InTransaction(t.Context(), func(ctx context.Context) error {
		_, err := client.Exec(ctx, "INSERT INTO "+table+" (id) VALUES (1), (1)")
		require.NoError(t, err,
			"deferred constraint is checked at COMMIT")
		return nil
	})
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	require.Equal(t, "23505", pgErr.Code)
	require.NotErrorIs(t, err, errs.CommitUnknown)

	var count int64
	require.NoError(t, client.QueryRow(t.Context(), "SELECT count(*) FROM "+table).Scan(&count))
	require.Zero(t, count)
}

func integrationClient(t *testing.T) *Client {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL must point to PostgreSQL")
	}
	client, err := New(t.Context(), Config{ConnectionString: dsn, Timeout: 5 * time.Second})
	require.NoError(t, err)
	t.Cleanup(client.Close)
	return client
}

func integrationTable(t *testing.T, client *Client, columns string) string {
	t.Helper()
	var random [8]byte
	rand.Read(random[:])
	schema := "fss_poolx_" + hex.EncodeToString(random[:])
	schemaSQL := pgx.Identifier{schema}.Sanitize()
	ctx := t.Context()
	_, err := client.Exec(ctx, "CREATE SCHEMA "+schemaSQL)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := client.Exec(ctx, "DROP SCHEMA "+schemaSQL+" CASCADE"); err != nil {
			t.Errorf("drop test schema: %v", err)
		}
	})
	table := pgx.Identifier{schema, "entries"}.Sanitize()
	_, err = client.Exec(ctx, "CREATE TABLE "+table+" ("+columns+")")
	require.NoError(t, err)
	return table
}

func TestQueryTimeoutWhileReadingRows(t *testing.T) {
	t.Parallel()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL must point to PostgreSQL")
	}
	ctx := t.Context()
	client, err := New(ctx, Config{ConnectionString: dsn, Timeout: 100 * time.Millisecond})
	require.NoError(t, err)
	t.Cleanup(client.Close)

	_, err = client.Exec(ctx, "SELECT pg_sleep(2)")
	require.ErrorIs(t, err, context.DeadlineExceeded)

	var value int
	err = client.QueryRow(ctx, "SELECT 1 FROM pg_sleep(2)").Scan(&value)
	require.ErrorIs(t, err, context.DeadlineExceeded)

	rows, err := client.Query(ctx, "SELECT 1 FROM pg_sleep(2)")
	if err == nil {
		defer rows.Close()
		require.False(t, rows.Next())
		err = rows.Err()
	}
	require.ErrorIs(t, err, context.DeadlineExceeded)
}
