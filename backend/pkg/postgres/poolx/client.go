package poolx

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/exaring/otelpgx"
	"github.com/georgysavva/scany/v2/pgxscan"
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

func (c *Client) Getx(ctx context.Context, dst any, sql string, args ...any) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return translate(pgxscan.Get(ctx, c.executor(ctx), dst, sql, args...))
}

func (c *Client) Selectx(ctx context.Context, dst any, sql string, args ...any) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return translate(pgxscan.Select(ctx, c.executor(ctx), dst, sql, args...))
}

func (c *Client) Execx(ctx context.Context, sql string, args ...any) error {
	_, err := c.ExecRows(ctx, sql, args...)
	return err
}

func (c *Client) ExecRows(ctx context.Context, sql string, args ...any) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	tag, err := c.executor(ctx).Exec(ctx, sql, args...)
	return tag.RowsAffected(), translate(err)
}

func translate(err error) error {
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
