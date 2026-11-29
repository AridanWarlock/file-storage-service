package list

import (
	"context"
	"fmt"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
)

type Postgres interface {
	ListFileMeta(ctx context.Context, query domain.FileQuery, limit core.PageLimit) ([]domain.FileMeta, int64, error)
}

type usecase struct {
	postgres Postgres
}

func New(postgres Postgres) Usecase { return &usecase{postgres: postgres} }

func (u *usecase) ListFiles(ctx context.Context, in Input) (Output, error) {
	if err := in.Validate(); err != nil {
		return Output{}, err
	}
	limit := defaultLimit
	if in.Limit != nil {
		limit = *in.Limit
	}
	files, total, err := u.postgres.ListFileMeta(ctx, in.Query, limit)
	if err != nil {
		return Output{}, fmt.Errorf("list files: %w", err)
	}
	return Output{Files: files, Total: total}, nil
}
