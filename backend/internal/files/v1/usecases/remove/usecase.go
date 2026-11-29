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
	MarkFilesToDelete(ctx context.Context, ids []int64) ([]domain.FileMeta, error)
	EnqueueFileJobs(ctx context.Context, jobs []domain.FileJob) error
}

type ContentRemover interface {
	RemovePendingContent(ctx context.Context, id uuid.UUID) error
}

type usecase struct {
	postgres Postgres
	remover  ContentRemover
}

func New(postgres Postgres, remover ContentRemover) Usecase {
	return &usecase{postgres: postgres, remover: remover}
}

func (u *usecase) ScheduleDeletion(ctx context.Context, in Input) error {
	if err := in.Validate(); err != nil {
		return err
	}
	_, err := u.schedule(ctx, in.IDs)
	return err
}

func (u *usecase) DeleteFiles(ctx context.Context, in Input) ([]Result, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	files, err := u.schedule(ctx, in.IDs)
	if err != nil {
		return nil, err
	}
	results := make([]Result, 0, len(in.IDs))
	outcomes := make(map[int64]error, len(files))
	for _, id := range in.IDs {
		result, done := outcomes[id]
		if !done {
			stored, found := files[id]
			result = errs.NotFound
			if found {
				result = u.remover.RemovePendingContent(ctx, stored)
			}
			outcomes[id] = result
		}
		results = append(results, Result{ID: id, Err: result})
	}
	return results, nil
}

func (u *usecase) schedule(ctx context.Context, ids []int64) (map[int64]uuid.UUID, error) {
	files := make(map[int64]uuid.UUID)
	err := u.postgres.InTransaction(ctx, func(ctx context.Context) error {
		marked, err := u.postgres.MarkFilesToDelete(ctx, ids)
		if err != nil || len(marked) == 0 {
			return err
		}
		now := time.Now()
		jobs := make([]domain.FileJob, 0, len(marked))
		for _, file := range marked {
			stored := file.StoredName()
			files[file.ID()] = stored
			jobs = append(jobs, domain.NewFileJob(domain.FileJobInput{
				StorageID: stored, Operation: domain.FileRemoveContent, AvailableAt: now,
			}))
		}
		return u.postgres.EnqueueFileJobs(ctx, jobs)
	})
	if err != nil {
		return nil, fmt.Errorf("schedule file removal: %w", err)
	}
	return files, nil
}
