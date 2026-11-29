package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"filestorage/internal/adapter/postgres/queries"
	"filestorage/internal/domain"
	"filestorage/pkg/core"
	"filestorage/pkg/postgres/poolx"
	"filestorage/pkg/sliceutils"
)

// After the lease expires, another worker can claim the job with a fresh token.
const fileJobLease = 30 * time.Second

func (r *Repository) EnqueueFileJobs(ctx context.Context, jobs []domain.FileJob) error {
	if err := r.queries.EnqueueFileJobs(ctx, enqueueFileJobsParams(jobs)); err != nil {
		return fmt.Errorf("enqueue file jobs: %w", poolx.Translate(err))
	}
	return nil
}

func (r *Repository) ExpediteUpload(ctx context.Context, id uuid.UUID) error {
	if err := r.queries.ExpediteUpload(ctx, queries.ExpediteUploadParams{
		StorageID: id,
		Operation: string(domain.FileRecoverUpload),
	}); err != nil {
		return fmt.Errorf("schedule upload recovery: %w", poolx.Translate(err))
	}
	return nil
}

func (r *Repository) ClaimFileJobs(ctx context.Context, limit core.PageLimit) ([]domain.FileJob, error) {
	rows, err := r.queries.ClaimFileJobs(ctx, queries.ClaimFileJobsParams{
		BatchSize:    int64(limit),
		LeaseSeconds: fileJobLease.Seconds(),
		Token:        uuid.New(),
	})
	if err != nil {
		return nil, fmt.Errorf("claim file jobs: %w", poolx.Translate(err))
	}
	return sliceutils.Map(rows, toFileJob), nil
}

func (r *Repository) LockFileJob(ctx context.Context, id uuid.UUID, token *uuid.UUID) (bool, error) {
	_, err := r.queries.LockFileJob(ctx, queries.LockFileJobParams{StorageID: id, Token: token})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("lock file job: %w", poolx.Translate(err))
	}
	return true, nil
}

func (r *Repository) LockRemovalJob(ctx context.Context, id uuid.UUID) (bool, error) {
	_, err := r.queries.LockRemovalJob(ctx, queries.LockRemovalJobParams{
		StorageID: id,
		Operation: string(domain.FileRemoveContent),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("lock removal job: %w", poolx.Translate(err))
	}
	return true, nil
}

func (r *Repository) DeleteFileJob(ctx context.Context, id uuid.UUID) error {
	if err := r.queries.DeleteFileJob(ctx, id); err != nil {
		return fmt.Errorf("delete file job: %w", poolx.Translate(err))
	}
	return nil
}
