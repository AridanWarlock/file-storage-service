package list

import (
	"context"
	"fmt"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
)

type Postgres interface {
	ListFiles(ctx context.Context, query domain.FileQuery, limit core.PageLimit) ([]domain.FileMeta, error)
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
	files, err := u.postgres.ListFiles(ctx, in.Query, limit+1)
	if err != nil {
		return Output{}, fmt.Errorf("list files: %w", err)
	}
	out := Output{Files: files}
	if uint64(len(files)) > limit {
		out.Files = files[:limit]
		cursor := in.Query.Cursor(out.Files[len(out.Files)-1])
		out.Next = &cursor
	}
	return out, nil
}
