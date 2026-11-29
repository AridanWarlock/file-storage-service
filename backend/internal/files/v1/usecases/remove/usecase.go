package remove

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
	"filestorage/pkg/postgres/tx"
)

type Postgres interface {
	tx.Manager
	MarkFilesToDelete(ctx context.Context, ids []int64) ([]uuid.UUID, error)
	EnqueueFileJobs(ctx context.Context, jobs []domain.FileJob) error
}

type usecase struct {
	postgres Postgres
}

func New(postgres Postgres) Usecase { return &usecase{postgres: postgres} }

func (u *usecase) DeleteFiles(ctx context.Context, in Input) error {
	if err := in.Validate(); err != nil {
		return err
	}
	err := u.postgres.InTransaction(ctx, func(ctx context.Context) error {
		ids, err := u.postgres.MarkFilesToDelete(ctx, in.IDs)
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			return errs.NotFound
		}
		now := time.Now()
		jobs := make([]domain.FileJob, len(ids))
		for i, id := range ids {
			jobs[i] = domain.NewFileJob(domain.FileJobInput{
				StorageID: id, Operation: domain.FileRemoveContent, AvailableAt: now,
			})
		}
		return u.postgres.EnqueueFileJobs(ctx, jobs)
	})
	if err != nil {
		return fmt.Errorf("schedule file removal: %w", err)
	}
	return nil
}
