package poolx

import (
	"context"
	"errors"
	"testing"
	"time"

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
