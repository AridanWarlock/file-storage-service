package poolx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"

	"filestorage/pkg/errs"
)

func TestTransactionDoesNotLeakAcrossClients(t *testing.T) {
	t.Parallel()
	writer, reader := integrationClient(t), integrationClient(t)
	table := integrationTable(t, writer, "id bigint PRIMARY KEY")
	insert := sq.Expr("INSERT INTO "+table+" (id) VALUES ($1)", int64(1))
	selectID := sq.Expr("SELECT id FROM " + table)
	ctx := t.Context()

	require.PanicsWithValue(t, "nested PostgreSQL transaction", func() {
		_ = writer.InTransaction(ctx, func(txCtx context.Context) error {
			require.NoError(t, writer.Execx(txCtx, insert))

			var id int64
			require.NoError(t, writer.Getx(txCtx, &id, selectID))
			require.EqualValues(t, 1, id)
			require.ErrorIs(t, reader.Getx(txCtx, &id, selectID), errs.NotFound)

			return writer.InTransaction(txCtx, func(context.Context) error {
				t.Fatal("nested transaction callback ran")
				return nil
			})
		})
	})
	var id int64
	require.ErrorIs(t, writer.Getx(ctx, &id, selectID), errs.NotFound)

	err := writer.InTransaction(ctx, func(txCtx context.Context) error {
		return writer.Execx(txCtx, insert)
	})
	require.NoError(t, err)
	require.NoError(t, reader.Getx(ctx, &id, selectID))
	require.EqualValues(t, 1, id)
}

func TestCanceledTransactionRollsBack(t *testing.T) {
	t.Parallel()
	client := integrationClient(t)
	table := integrationTable(t, client, "id bigint PRIMARY KEY")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	err := client.InTransaction(ctx, func(txCtx context.Context) error {
		if err := client.Execx(txCtx, sq.Expr("INSERT INTO "+table+" (id) VALUES (1)")); err != nil {
			return err
		}
		cancel()
		return nil
	})
	require.ErrorIs(t, err, context.Canceled)

	var id int64
	require.ErrorIs(t, client.Getx(t.Context(), &id, sq.Expr("SELECT id FROM "+table)), errs.NotFound)
}

func TestDeferredConstraintRejectsCommit(t *testing.T) {
	t.Parallel()
	client := integrationClient(t)
	table := integrationTable(t, client, "id bigint UNIQUE DEFERRABLE INITIALLY DEFERRED")

	err := client.InTransaction(t.Context(), func(ctx context.Context) error {
		require.NoError(t, client.Execx(ctx, sq.Expr("INSERT INTO "+table+" (id) VALUES (1), (1)")),
			"deferred constraint is checked at COMMIT")
		return nil
	})
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	require.Equal(t, "23505", pgErr.Code)
	require.NotErrorIs(t, err, errs.CommitUnknown)

	var rows []int64
	require.NoError(t, client.Selectx(t.Context(), &rows, sq.Expr("SELECT id FROM "+table)))
	require.Empty(t, rows)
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
	require.NoError(t, client.Execx(t.Context(), sq.Expr("CREATE SCHEMA "+schemaSQL)))
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.Execx(ctx, sq.Expr("DROP SCHEMA "+schemaSQL+" CASCADE")); err != nil {
			t.Errorf("drop test schema: %v", err)
		}
	})
	table := pgx.Identifier{schema, "entries"}.Sanitize()
	require.NoError(t, client.Execx(t.Context(), sq.Expr("CREATE TABLE "+table+" ("+columns+")")))
	return table
}
