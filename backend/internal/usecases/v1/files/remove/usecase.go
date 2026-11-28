package remove

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
	"filestorage/pkg/telemetry"
)

type Postgres interface {
	InTransaction(ctx context.Context, fn func(ctx context.Context) error) error
	MarkFilesToDelete(ctx context.Context, ids []int64) ([]uuid.UUID, error)
	EnqueueFileJobs(ctx context.Context, ids []uuid.UUID, operation domain.FileOperation, availableAt time.Time) error
}

type usecase struct {
	postgres Postgres
}

func New(postgres Postgres) Usecase { return &usecase{postgres: postgres} }

func (u *usecase) DeleteFiles(ctx context.Context, in Input) (err error) {
	ctx, span := telemetry.Start(ctx, "schedule file deletion")
	defer func() { telemetry.End(span, err) }()
	if err := in.Validate(); err != nil {
		return err
	}
	err = u.postgres.InTransaction(ctx, func(ctx context.Context) error {
		ids, err := u.postgres.MarkFilesToDelete(ctx, in.IDs)
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			return errs.NotFound
		}
		return u.postgres.EnqueueFileJobs(ctx, ids, domain.FileRemoveContent, time.Now())
	})
	if err != nil {
		return fmt.Errorf("schedule file removal: %w", err)
	}
	return nil
}
