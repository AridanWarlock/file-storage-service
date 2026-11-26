package poolx

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/georgysavva/scany/v2/pgxscan"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"filestorage/pkg/errs"
)

const connectTimeout = 5 * time.Second

var ErrBuildQuery = errors.New("build SQL query")

type Config struct {
	ConnectionString string
	Timeout          time.Duration
}

type SQLizer interface {
	ToSql() (string, []any, error)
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

	pool, err := pgxpool.New(ctx, cfg.ConnectionString)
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

func (c *Client) Getx(ctx context.Context, dst any, query SQLizer) error {
	sql, args, err := build(query)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return translate(pgxscan.Get(ctx, c.executor(ctx), dst, sql, args...))
}

func (c *Client) Selectx(ctx context.Context, dst any, query SQLizer) error {
	sql, args, err := build(query)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return translate(pgxscan.Select(ctx, c.executor(ctx), dst, sql, args...))
}

func (c *Client) Execx(ctx context.Context, query SQLizer) error {
	_, err := c.ExecRows(ctx, query)
	return err
}

func (c *Client) ExecRows(ctx context.Context, query SQLizer) (int64, error) {
	sql, args, err := build(query)
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	tag, err := c.executor(ctx).Exec(ctx, sql, args...)
	return tag.RowsAffected(), translate(err)
}

func build(query SQLizer) (string, []any, error) {
	sql, args, err := query.ToSql()
	if err != nil {
		return "", nil, fmt.Errorf("%w: %w", ErrBuildQuery, err)
	}
	return sql, args, nil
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
