package postgres

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"

	"filestorage/pkg/postgres/poolx"
)

type Repository struct {
	pool    *poolx.Client
	builder sq.StatementBuilderType
}

func New(ctx context.Context, cfg Config) (*Repository, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return open(ctx, cfg.ConnectionString(), cfg.Timeout)
}

func open(ctx context.Context, connectionString string, timeout time.Duration) (*Repository, error) {
	pool, err := poolx.New(ctx, poolx.Config{ConnectionString: connectionString, Timeout: timeout})
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL repository: %w", err)
	}
	return &Repository{pool: pool, builder: sq.StatementBuilder.PlaceholderFormat(sq.Dollar)}, nil
}

func (r *Repository) InTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return r.pool.InTransaction(ctx, fn)
}

func (r *Repository) Close() { r.pool.Close() }
