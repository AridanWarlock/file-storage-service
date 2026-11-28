package processjobs

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
	"filestorage/pkg/errs"
	"filestorage/pkg/telemetry"
)

type Postgres interface {
	ClaimFileJobs(ctx context.Context, limit core.PageLimit) ([]domain.FileJob, error)
	GetFileByStorageID(ctx context.Context, id uuid.UUID) (domain.FileMeta, error)
	InTransaction(ctx context.Context, fn func(ctx context.Context) error) error
	LockFileJob(ctx context.Context, id uuid.UUID, token *uuid.UUID) (bool, error)
	MarkFileLoaded(ctx context.Context, id uuid.UUID) error
	DeleteFileByStorageID(ctx context.Context, id uuid.UUID, state domain.FileState) error
	DeleteFileJob(ctx context.Context, id uuid.UUID) error
}

type Storage interface {
	Recover(id uuid.UUID, expectedSize int64) (bool, error)
	Remove(id uuid.UUID) error
}

type Usecase struct {
	postgres Postgres
	storage  Storage
	tracer   trace.Tracer
}

func New(postgres Postgres, storage Storage, tracer trace.Tracer) *Usecase {
	return &Usecase{postgres: postgres, storage: storage, tracer: tracer}
}

func (u *Usecase) Run(ctx context.Context) error {
	const batchSize core.PageLimit = 16
	jobs, err := u.postgres.ClaimFileJobs(ctx, batchSize)
	if err != nil {
		return err
	}
	var failures error
	for _, job := range jobs {
		if err := ctx.Err(); err != nil {
			return errors.Join(failures, err)
		}
		if err := u.runJob(ctx, job); err != nil {
			failures = errors.Join(failures, fmt.Errorf("%s file %s: %w", job.Operation, job.StorageID, err))
		}
	}
	return failures
}

func (u *Usecase) runJob(ctx context.Context, job domain.FileJob) (err error) {
	ctx, span := u.tracer.Start(ctx, "process file job")
	defer func() { telemetry.End(span, err) }()
	switch job.Operation {
	case domain.FileRecoverUpload:
		return u.recoverUpload(ctx, job)
	case domain.FileRemoveContent:
		if err := u.storage.Remove(job.StorageID); err != nil {
			return err
		}
		return u.finish(ctx, job, func(ctx context.Context) error {
			return u.postgres.DeleteFileByStorageID(ctx, job.StorageID, domain.FileToDelete)
		})
	default:
		return fmt.Errorf("unexpected file job operation %q", job.Operation)
	}
}

func (u *Usecase) recoverUpload(ctx context.Context, job domain.FileJob) error {
	file, err := u.postgres.GetFileByStorageID(ctx, job.StorageID)
	if err != nil && !errors.Is(err, errs.NotFound) {
		return err
	}
	if err == nil && file.State() != domain.FileUploading {
		return u.finish(ctx, job, func(context.Context) error { return nil })
	}
	var verificationErr error
	if err == nil {
		var matches bool
		matches, verificationErr = u.storage.Recover(job.StorageID, file.Size())
		if matches && verificationErr == nil {
			return u.finish(ctx, job, func(ctx context.Context) error {
				return u.postgres.MarkFileLoaded(ctx, job.StorageID)
			})
		}
	}
	if err := u.storage.Remove(job.StorageID); err != nil {
		return errors.Join(verificationErr, err)
	}
	return errors.Join(verificationErr, u.finish(ctx, job, func(ctx context.Context) error {
		return u.postgres.DeleteFileByStorageID(ctx, job.StorageID, domain.FileUploading)
	}))
}

func (u *Usecase) finish(ctx context.Context, job domain.FileJob, change func(ctx context.Context) error) error {
	return u.postgres.InTransaction(ctx, func(ctx context.Context) error {
		owned, err := u.postgres.LockFileJob(ctx, job.StorageID, &job.Token)
		if err != nil || !owned {
			return err
		}
		if err := change(ctx); err != nil {
			return err
		}
		return u.postgres.DeleteFileJob(ctx, job.StorageID)
	})
}
