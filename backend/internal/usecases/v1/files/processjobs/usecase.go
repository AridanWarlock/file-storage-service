package processjobs

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
)

type Postgres interface {
	ClaimFileJobs(ctx context.Context, limit core.PageLimit) ([]domain.FileJob, error)
	CompleteFileJob(ctx context.Context, job domain.FileJob) error
}

type Volume interface {
	Publish(id uuid.UUID) error
	Remove(id uuid.UUID) error
}

type Worker struct {
	postgres Postgres
	volume   Volume
}

func New(postgres Postgres, volume Volume) *Worker {
	return &Worker{postgres: postgres, volume: volume}
}

func (w *Worker) Run(ctx context.Context) error {
	const batchSize core.PageLimit = 16
	jobs, err := w.postgres.ClaimFileJobs(ctx, batchSize)
	if err != nil {
		return err
	}
	var failures error
	for _, job := range jobs {
		if err := ctx.Err(); err != nil {
			return errors.Join(failures, err)
		}
		if err := w.runJob(ctx, job); err != nil {
			failures = errors.Join(failures, fmt.Errorf("%s file %s: %w", job.Operation, job.StorageID, err))
		}
	}
	return failures
}

func (w *Worker) runJob(ctx context.Context, job domain.FileJob) error {
	var err error
	switch job.Operation {
	case domain.PublishUpload:
		err = w.volume.Publish(job.StorageID)
	case domain.StageUpload, domain.RemoveContent:
		err = w.volume.Remove(job.StorageID)
	default:
		return fmt.Errorf("unexpected file job operation %q", job.Operation)
	}
	if err != nil {
		return err
	}
	return w.postgres.CompleteFileJob(ctx, job)
}
