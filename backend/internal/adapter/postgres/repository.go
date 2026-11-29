package postgres

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel/trace"

	"filestorage/pkg/postgres/poolx"
)

type Repository struct {
	pool *poolx.Client
}

func New(ctx context.Context, cfg Config, tracer trace.TracerProvider) (*Repository, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	dsn, err := cfg.ConnectionString()
	if err != nil {
		return nil, err
	}
	pool, err := poolx.New(ctx, poolx.Config{ConnectionString: dsn, Timeout: cfg.Timeout, TracerProvider: tracer})
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL repository: %w", err)
	}
	return &Repository{pool: pool}, nil
}

func (r *Repository) InTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return r.pool.InTransaction(ctx, fn)
}

func (r *Repository) Close() { r.pool.Close() }
