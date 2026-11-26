package postgres

import (
	"context"
	"time"

	sq "github.com/Masterminds/squirrel"

	"file-storage-service/pkg/postgres/poolx"
)

type Config struct {
	DSN     string
	Timeout time.Duration
}

type Repository struct {
	pool    *poolx.Client
	builder sq.StatementBuilderType
}

func New(ctx context.Context, cfg Config) (*Repository, error) {
	pool, err := poolx.New(ctx, poolx.Config{DSN: cfg.DSN, Timeout: cfg.Timeout})
	if err != nil {
		return nil, err
	}
	return &Repository{
		pool:    pool,
		builder: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
	}, nil
}

func (r *Repository) Close() {
	r.pool.Close()
}
