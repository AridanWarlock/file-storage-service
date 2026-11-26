package postgres

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
	"filestorage/pkg/errs"
)

type jobRow struct {
	StorageID uuid.UUID            `db:"storage_id"`
	Token     uuid.UUID            `db:"token"`
	Operation domain.FileOperation `db:"operation"`
}

func (r *Repository) ReserveUploads(ctx context.Context, ids []uuid.UUID) error {
	q := r.builder.Insert("file_jobs").Columns("storage_id", "operation", "available_at")
	for _, id := range ids {
		q = q.Values(id, domain.StageUpload, sq.Expr("now() + interval '10 minutes'"))
	}
	if err := r.pool.Execx(ctx, q); err != nil {
		return fmt.Errorf("reserve uploads: %w", err)
	}
	return nil
}

func (r *Repository) ActivateUploads(ctx context.Context, files []domain.Attributes) ([]domain.File, error) {
	ids := make([]uuid.UUID, len(files))
	for i, file := range files {
		ids[i] = file.StoredName()
	}
	var accepted []domain.File
	err := r.pool.InTransaction(ctx, func(ctx context.Context) error {
		q := r.builder.Update("file_jobs").
			Set("operation", domain.PublishUpload).Set("available_at", sq.Expr("now()")).
			Where(sq.Eq{"storage_id": ids, "operation": domain.StageUpload, "token": nil}).
			Where("available_at > now()")
		n, err := r.pool.ExecRows(ctx, q)
		if err != nil {
			return fmt.Errorf("queue upload publication: %w", err)
		}
		if n != int64(len(files)) {
			return fmt.Errorf("%w: upload reservation expired", errs.Conflict)
		}
		accepted, err = r.insertFiles(ctx, files)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("activate upload batch: %w", err)
	}
	return accepted, nil
}

func (r *Repository) ExpireUploads(ctx context.Context, ids []uuid.UUID) error {
	q := r.builder.Update("file_jobs").Set("available_at", sq.Expr("now()")).
		Where(sq.Eq{"storage_id": ids, "operation": domain.StageUpload, "token": nil})
	if err := r.pool.Execx(ctx, q); err != nil {
		return fmt.Errorf("expire stalled uploads: %w", err)
	}
	return nil
}

func (r *Repository) ClaimFileJobs(ctx context.Context, limit core.PageLimit) ([]domain.FileJob, error) {
	q := sq.Expr(`WITH next AS (
		SELECT storage_id FROM file_jobs
		WHERE available_at <= now()
		ORDER BY available_at, storage_id LIMIT $1 FOR UPDATE SKIP LOCKED
	)
	UPDATE file_jobs AS j SET available_at = now() + interval '30 seconds', token = $2
	FROM next WHERE j.storage_id = next.storage_id
	RETURNING j.storage_id, j.operation, j.token`, limit, uuid.New())
	var rows []jobRow
	if err := r.pool.Selectx(ctx, &rows, q); err != nil {
		return nil, fmt.Errorf("claim file jobs: %w", err)
	}
	jobs := make([]domain.FileJob, len(rows))
	for i, row := range rows {
		jobs[i] = domain.FileJob{StorageID: row.StorageID, Operation: row.Operation, Token: row.Token}
	}
	return jobs, nil
}

func (r *Repository) CompleteFileJob(ctx context.Context, job domain.FileJob) error {
	q := sq.Expr(`WITH published AS (
		UPDATE file_metadata SET ready = true WHERE stored_file_name = $1
		AND EXISTS (SELECT 1 FROM file_jobs WHERE storage_id = $1 AND token = $2 AND operation = 'publish')
		RETURNING stored_file_name
	)
	DELETE FROM file_jobs WHERE storage_id = $1 AND token = $2
	AND (operation <> 'publish' OR EXISTS (SELECT 1 FROM published))`, job.StorageID, job.Token)
	if err := r.pool.Execx(ctx, q); err != nil {
		return fmt.Errorf("complete file job: %w", err)
	}
	return nil
}
