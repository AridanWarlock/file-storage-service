package poolx

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/trace"

	"filestorage/pkg/errs"
)

const connectTimeout = 5 * time.Second

type Config struct {
	ConnectionString string
	Timeout          time.Duration
	TracerProvider   trace.TracerProvider
}

type executor interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Client struct {
	pool    *pgxpool.Pool
	timeout time.Duration
}

func New(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.Timeout <= 0 {
		return nil, fmt.Errorf("%w: PostgreSQL timeout must be positive", errs.InvalidInput)
	}
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()

	parsed, err := pgxpool.ParseConfig(cfg.ConnectionString)
	if err != nil {
		return nil, fmt.Errorf("parse PostgreSQL pool configuration: %w", err)
	}
	if cfg.TracerProvider != nil {
		parsed.ConnConfig.Tracer = otelpgx.NewTracer(
			otelpgx.WithTracerProvider(cfg.TracerProvider),
			otelpgx.WithDisableSQLStatementInAttributes(),
		)
	}
	pool, err := pgxpool.NewWithConfig(ctx, parsed)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL pool: %w", err)
	}
	return newClient(ctx, pool, cfg.Timeout)
}

func newClient(ctx context.Context, pool *pgxpool.Pool, timeout time.Duration) (*Client, error) {
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping PostgreSQL: %w", err)
	}
	return &Client{pool: pool, timeout: timeout}, nil
}

func (c *Client) queryContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, c.timeout)
}

func (c *Client) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	ctx, cancel := c.queryContext(ctx)
	defer cancel()
	return c.executor(ctx).Exec(ctx, sql, args...)
}

func (c *Client) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	ctx, cancel := c.queryContext(ctx)
	rows, err := c.executor(ctx).Query(ctx, sql, args...)
	if err != nil {
		cancel()
		return nil, err
	}
	return timedRows{Rows: rows, cancel: cancel}, nil
}

func (c *Client) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	ctx, cancel := c.queryContext(ctx)
	return timedRow{Row: c.executor(ctx).QueryRow(ctx, sql, args...), cancel: cancel}
}

func Translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: %w", errs.NotFound, err)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505", "23503":
			return fmt.Errorf("%w: %w", errs.Conflict, err)
		case "40001", "40P01":
			return fmt.Errorf("%w: %w", errs.Unavailable, err)
		}
	}
	return err
}

func (c *Client) Close() {
	c.pool.Close()
}

type timedRows struct {
	pgx.Rows
	cancel context.CancelFunc
}

func (r timedRows) Close() {
	defer r.cancel()
	r.Rows.Close()
}

func (r timedRows) Next() bool {
	if r.Rows.Next() {
		return true
	}
	r.cancel()
	return false
}

type timedRow struct {
	pgx.Row
	cancel context.CancelFunc
}

func (r timedRow) Scan(dest ...any) error {
	defer r.cancel()
	return r.Row.Scan(dest...)
}
