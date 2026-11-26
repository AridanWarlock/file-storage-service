package remove

import (
	"context"
	"fmt"

	"filestorage/internal/domain"
)

type Postgres interface {
	DeleteFiles(ctx context.Context, ids []domain.FileID) error
}

type usecase struct {
	postgres Postgres
}

func New(postgres Postgres) Usecase {
	return &usecase{postgres: postgres}
}

func (u *usecase) DeleteFiles(ctx context.Context, in Input) error {
	if err := in.Validate(); err != nil {
		return err
	}
	if err := u.postgres.DeleteFiles(ctx, in.IDs); err != nil {
		return fmt.Errorf("schedule file removal: %w", err)
	}
	return nil
}
