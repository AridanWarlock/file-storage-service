package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
	"filestorage/pkg/errs"
	"filestorage/pkg/sliceutils"
)

const fileJobLease = 30 * time.Second

func (r *Repository) EnqueueFileJobs(ctx context.Context, ids []uuid.UUID, operation domain.FileOperation, availableAt time.Time) error {
	q := r.builder.Insert(jobTable).Columns(jobInsertColumns...)
	for _, id := range ids {
		q = q.Values(id, operation, availableAt)
	}
	if err := r.pool.Execx(ctx, q); err != nil {
		return fmt.Errorf("enqueue file jobs: %w", err)
	}
	return nil
}

func (r *Repository) ExpediteUpload(ctx context.Context, id uuid.UUID) error {
	q := r.builder.Update(jobTable).
		Set(jobAvailableAt, sq.Expr("now()")).
		Where(sq.Eq{jobStorageID: id, jobOperation: domain.FileRecoverUpload, jobToken: nil})
	if err := r.pool.Execx(ctx, q); err != nil {
		return fmt.Errorf("schedule upload recovery: %w", err)
	}
	return nil
}

func (r *Repository) ClaimFileJobs(ctx context.Context, limit core.PageLimit) ([]domain.FileJob, error) {
	next := sq.Select(jobStorageID).From(jobTable).
		Where(jobAvailableAt+" <= now()").
		OrderBy(jobAvailableAt, jobStorageID).
		Limit(limit).
		Suffix("FOR UPDATE SKIP LOCKED")
	q := r.builder.Update(jobTable+" AS j").
		PrefixExpr(sq.Expr("WITH next AS (?)", next)).
		Set(jobAvailableAt, sq.Expr("now() + (? * interval '1 second')", fileJobLease.Seconds())).
		Set(jobToken, uuid.New()).
		From("next").
		Where("j." + jobStorageID + " = next." + jobStorageID).
		Suffix("RETURNING " + strings.Join(jobClaimColumns, ", "))
	var rows []jobRow
	if err := r.pool.Selectx(ctx, &rows, q); err != nil {
		return nil, fmt.Errorf("claim file jobs: %w", err)
	}
	return sliceutils.Map(rows, jobRow.toDomain), nil
}

func (r *Repository) LockFileJob(ctx context.Context, id uuid.UUID, token *uuid.UUID) (bool, error) {
	match := sq.Eq{jobStorageID: id, jobToken: nil}
	if token != nil {
		match[jobToken] = *token
	}
	q := r.builder.Select(jobStorageID).From(jobTable).
		Where(match).
		Suffix("FOR UPDATE")
	var storedID uuid.UUID
	err := r.pool.Getx(ctx, &storedID, q)
	if errors.Is(err, errs.NotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("lock file job: %w", err)
	}
	return true, nil
}

func (r *Repository) DeleteFileJob(ctx context.Context, id uuid.UUID) error {
	q := r.builder.Delete(jobTable).Where(sq.Eq{jobStorageID: id})
	if err := r.pool.Execx(ctx, q); err != nil {
		return fmt.Errorf("delete file job: %w", err)
	}
	return nil
}
