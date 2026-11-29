package list

import (
	"context"
	"fmt"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
)

type Postgres interface {
	ListAllFileMeta(ctx context.Context) ([]domain.FileMeta, error)
	ListFileMeta(ctx context.Context, query domain.FileQuery, page core.Page) ([]domain.FileMeta, int64, error)
}

type usecase struct {
	postgres Postgres
}

func New(postgres Postgres) Usecase { return &usecase{postgres: postgres} }

func (u *usecase) ListAllFiles(ctx context.Context) ([]domain.FileMeta, error) {
	return u.postgres.ListAllFileMeta(ctx)
}

func (u *usecase) ListFiles(ctx context.Context, in Input) (Output, error) {
	if err := in.Query.Validate(); err != nil {
		return Output{}, err
	}
	limit := defaultLimit
	if in.Limit != nil {
		limit = *in.Limit
	}
	page, err := core.NewPage(limit, in.Offset)
	if err != nil {
		return Output{}, err
	}
	files, total, err := u.postgres.ListFileMeta(ctx, in.Query, page)
	if err != nil {
		return Output{}, fmt.Errorf("list files: %w", err)
	}
	return Output{Files: files, Total: total}, nil
}
