package poolx

import (
	"context"
	"errors"
	"testing"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/puddle/v2"
	"github.com/stretchr/testify/require"

	"filestorage/pkg/errs"
)

func TestFailedPingClosesPool(t *testing.T) {
	t.Parallel()
	config, err := pgxpool.ParseConfig("postgres://localhost:1/postgres?sslmode=disable")
	require.NoError(t, err)
	pool, err := pgxpool.NewWithConfig(t.Context(), config)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = newClient(ctx, pool, time.Second)
	require.ErrorIs(t, err, context.Canceled)
	require.ErrorIs(t, pool.Ping(t.Context()), puddle.ErrClosedPool)
}

func TestQueryBuildErrorPreservesCause(t *testing.T) {
	t.Parallel()
	client := &Client{}
	query := sq.Select().From("entries")
	ctx := t.Context()

	var field int
	require.ErrorIs(t, client.Getx(ctx, &field, query), ErrBuildQuery)
	var fields []int
	require.ErrorIs(t, client.Selectx(ctx, &fields, query), ErrBuildQuery)
	require.ErrorIs(t, client.Execx(ctx, query), ErrBuildQuery)
}

func TestCommitKeepsUnknownOutcome(t *testing.T) {
	t.Parallel()
	connectionLost := errors.New("connection lost")
	err := commitError(connectionLost)
	require.ErrorIs(t, err, errs.CommitUnknown)
	require.ErrorIs(t, err, connectionLost)
}

func TestNilTransactionCallbackPanics(t *testing.T) {
	t.Parallel()
	require.PanicsWithValue(t, "nil PostgreSQL transaction callback", func() {
		_ = (&Client{}).InTransaction(t.Context(), nil)
	})
}
