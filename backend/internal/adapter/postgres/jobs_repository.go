package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
	"filestorage/pkg/errs"
	"filestorage/pkg/sliceutils"
)

// After the lease expires, another worker can claim the job with a fresh token.
const fileJobLease = 30 * time.Second

func (r *Repository) EnqueueFileJobs(ctx context.Context, jobs []domain.FileJob) error {
	const sql = `INSERT INTO file_jobs (storage_id, operation, available_at)
		SELECT * FROM unnest($1::uuid[], $2::text[], $3::timestamptz[])`
	ids := make([]uuid.UUID, len(jobs))
	operations := make([]string, len(jobs))
	times := make([]time.Time, len(jobs))
	for i, job := range jobs {
		var row fileJobRow
		row.fromDomain(job)
		ids[i], operations[i], times[i] = row.StorageID, string(row.Operation), row.AvailableAt
	}
	if err := r.pool.Execx(ctx, sql, ids, operations, times); err != nil {
		return fmt.Errorf("enqueue file jobs: %w", err)
	}
	return nil
}

func (r *Repository) ExpediteUpload(ctx context.Context, id uuid.UUID) error {
	const sql = `UPDATE file_jobs SET available_at = now() WHERE storage_id = $1 AND operation = $2 AND token IS NULL`
	if err := r.pool.Execx(ctx, sql, id, domain.FileRecoverUpload); err != nil {
		return fmt.Errorf("schedule upload recovery: %w", err)
	}
	return nil
}

func (r *Repository) ClaimFileJobs(ctx context.Context, limit core.PageLimit) ([]domain.FileJob, error) {
	const sql = `WITH next AS (
		SELECT storage_id FROM file_jobs WHERE available_at <= now()
		ORDER BY available_at, storage_id LIMIT $1 FOR UPDATE SKIP LOCKED
	)
	UPDATE file_jobs AS j SET available_at = now() + ($2 * interval '1 second'), token = $3
	FROM next WHERE j.storage_id = next.storage_id
	RETURNING j.storage_id, j.operation, j.available_at, j.token`
	var rows []fileJobRow
	if err := r.pool.Selectx(ctx, &rows, sql, int64(limit), fileJobLease.Seconds(), uuid.New()); err != nil {
		return nil, fmt.Errorf("claim file jobs: %w", err)
	}
	return sliceutils.Map(rows, fileJobRow.toDomain), nil
}

func (r *Repository) LockFileJob(ctx context.Context, id uuid.UUID, token *uuid.UUID) (bool, error) {
	// Match the lease token before changing storage or acknowledging work.
	const sql = `SELECT storage_id FROM file_jobs WHERE storage_id = $1 AND token IS NOT DISTINCT FROM $2 FOR UPDATE`
	var storedID uuid.UUID
	err := r.pool.Getx(ctx, &storedID, sql, id, token)
	if errors.Is(err, errs.NotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("lock file job: %w", err)
	}
	return true, nil
}

func (r *Repository) DeleteFileJob(ctx context.Context, id uuid.UUID) error {
	const sql = `DELETE FROM file_jobs WHERE storage_id = $1`
	if err := r.pool.Execx(ctx, sql, id); err != nil {
		return fmt.Errorf("delete file job: %w", err)
	}
	return nil
}
