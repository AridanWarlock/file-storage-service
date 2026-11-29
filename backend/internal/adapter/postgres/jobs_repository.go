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
	ctx, cancel := r.pool.QueryContext(ctx)
	defer cancel()
	if err := r.queries(ctx).EnqueueFileJobs(ctx, enqueueFileJobsParams(jobs)); err != nil {
		return fmt.Errorf("enqueue file jobs: %w", poolx.Translate(err))
	}
	return nil
}

func (r *Repository) ExpediteUpload(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := r.pool.QueryContext(ctx)
	defer cancel()
	if err := r.queries(ctx).ExpediteUpload(ctx, queries.ExpediteUploadParams{
		StorageID: id,
		Operation: string(domain.FileRecoverUpload),
	}); err != nil {
		return fmt.Errorf("schedule upload recovery: %w", poolx.Translate(err))
	}
	return nil
}

func (r *Repository) ClaimFileJobs(ctx context.Context, limit core.PageLimit) ([]domain.FileJob, error) {
	ctx, cancel := r.pool.QueryContext(ctx)
	defer cancel()
	rows, err := r.queries(ctx).ClaimFileJobs(ctx, queries.ClaimFileJobsParams{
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
	ctx, cancel := r.pool.QueryContext(ctx)
	defer cancel()
	_, err := r.queries(ctx).LockFileJob(ctx, queries.LockFileJobParams{StorageID: id, Token: token})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("lock file job: %w", poolx.Translate(err))
	}
	return true, nil
}

func (r *Repository) DeleteFileJob(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := r.pool.QueryContext(ctx)
	defer cancel()
	if err := r.queries(ctx).DeleteFileJob(ctx, id); err != nil {
		return fmt.Errorf("delete file job: %w", poolx.Translate(err))
	}
	return nil
}
