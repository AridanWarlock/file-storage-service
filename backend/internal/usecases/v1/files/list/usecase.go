package list

import (
	"context"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/core"
)

type Postgres interface {
	ListFiles(context.Context, *domain.FileID, *core.PageLimit) ([]domain.File, error)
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
	files, err := u.postgres.ListFiles(ctx, in.AfterID, in.Limit)
	return Output{Files: files}, err
}
