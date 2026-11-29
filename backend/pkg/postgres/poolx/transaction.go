package poolx

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"filestorage/pkg/errs"
)

type transactionKey struct{ client *Client }

func (c *Client) executor(ctx context.Context) executor {
	if tx, ok := ctx.Value(transactionKey{client: c}).(pgx.Tx); ok {
		return tx
	}
	return c.pool
}

func (c *Client) InTransaction(ctx context.Context, fn func(context.Context) error) error {
	return c.inTransaction(ctx, pgx.TxOptions{}, fn)
}

func (c *Client) ReadSnapshot(ctx context.Context, fn func(context.Context) error) error {
	return c.inTransaction(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, fn)
}

func (c *Client) inTransaction(ctx context.Context, opts pgx.TxOptions, fn func(context.Context) error) (err error) {
	if fn == nil {
		panic("nil PostgreSQL transaction callback")
	}
	key := transactionKey{client: c}
	if _, ok := ctx.Value(key).(pgx.Tx); ok {
		panic("nested PostgreSQL transaction")
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	tx, err := c.pool.BeginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), c.timeout)
		defer cancel()
		if rollbackErr := tx.Rollback(cleanupCtx); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			err = errors.Join(err, fmt.Errorf("rollback transaction: %w", rollbackErr))
		}
	}()

	ctx = context.WithValue(ctx, key, tx)
	if err := fn(ctx); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return commitError(tx.Commit(ctx))
}

func commitError(err error) error {
	if err == nil {
		return nil
	}
	// A deferred constraint can explicitly reject COMMIT on the server.
	var serverErr *pgconn.PgError
	if errors.Is(err, pgx.ErrTxCommitRollback) ||
		(errors.As(err, &serverErr) && strings.HasPrefix(serverErr.Code, "23")) {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return fmt.Errorf("%w: %w", errs.CommitUnknown, err)
}
