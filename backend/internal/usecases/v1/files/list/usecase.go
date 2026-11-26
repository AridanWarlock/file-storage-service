package list

import (
	"context"
	"fmt"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
)

type Postgres interface {
	ListFiles(ctx context.Context, filter domain.FileQuery, limit core.PageLimit) ([]domain.File, error)
}

type usecase struct {
	postgres Postgres
}

func New(postgres Postgres) Usecase {
	return &usecase{postgres: postgres}
}

func (u *usecase) ListFiles(ctx context.Context, in Input) (Output, error) {
	if err := in.Validate(); err != nil {
		return Output{}, err
	}
	limit := defaultLimit
	if in.Limit != nil {
		limit = *in.Limit
	}
	files, err := u.postgres.ListFiles(ctx, in.Filter, limit)
	if err != nil {
		return Output{}, fmt.Errorf("list files: %w", err)
	}
	return Output{Files: files}, nil
}
