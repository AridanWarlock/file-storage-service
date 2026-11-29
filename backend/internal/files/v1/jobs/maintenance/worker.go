package maintenance

import (
	"context"
	"errors"
	"fmt"
	"time"

	"filestorage/internal/domain"
	"filestorage/internal/files/v1/usecases/recoverupload"
	"filestorage/internal/files/v1/usecases/removecontent"
	"filestorage/pkg/core"
	"filestorage/pkg/logger"
	"filestorage/pkg/worker"
)

const (
	pollInterval                = 500 * time.Millisecond
	batchSize    core.PageLimit = 16
)

type Postgres interface {
	ClaimFileJobs(ctx context.Context, limit core.PageLimit) ([]domain.FileJob, error)
}

type ContentRemover interface {
	RemoveContent(ctx context.Context, in removecontent.Input) error
}

type task struct {
	postgres Postgres
	recover  recoverupload.Usecase
	remove   ContentRemover
}

func NewWorker(postgres Postgres, recover recoverupload.Usecase, remove ContentRemover, log logger.Logger) *worker.Worker {
	return worker.New(&task{postgres: postgres, recover: recover, remove: remove}, pollInterval, log)
}

func (t *task) Run(ctx context.Context) error {
	jobs, err := t.postgres.ClaimFileJobs(ctx, batchSize)
	if err != nil {
		return err
	}
	var failures error
	for _, job := range jobs {
		if err := ctx.Err(); err != nil {
			return errors.Join(failures, err)
		}
		if err := t.dispatch(ctx, job); err != nil {
			failures = errors.Join(failures, fmt.Errorf("%s file %s: %w", job.Operation(), job.StorageID(), err))
		}
	}
	return failures
}

func (t *task) dispatch(ctx context.Context, job domain.FileJob) error {
	token := job.LeaseToken()
	if token == nil {
		return errors.New("claimed job is missing a lease token")
	}
	id := job.StorageID()
	switch job.Operation() {
	case domain.FileRecoverUpload:
		return t.recover.RecoverUpload(ctx, recoverupload.Input{StorageID: id, LeaseToken: *token})
	case domain.FileRemoveContent:
		return t.remove.RemoveContent(ctx, removecontent.Input{StorageID: id, LeaseToken: *token})
	default:
		return fmt.Errorf("unexpected file job operation %q", job.Operation())
	}
}
