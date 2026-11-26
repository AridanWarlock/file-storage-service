package postgres

import (
	"context"
	"fmt"
	"strings"

	sq "github.com/Masterminds/squirrel"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
	"filestorage/pkg/errs"
)

func (r *Repository) ListFiles(
	ctx context.Context,
	filter domain.FileQuery,
	limit core.PageLimit,
) ([]domain.File, error) {
	column := fileUploadedAt
	switch filter.Sort {
	case domain.SortFileName:
		column = fileOriginalName
	case domain.SortFileSize:
		column = fileSize
	}
	direction := " ASC"
	if filter.Descending {
		direction = " DESC"
	}
	q := r.builder.Select(fileColumns...).From(fileTable).
		Where(sq.Eq{"ready": true}).
		OrderBy(column+direction, fileID+direction).
		Limit(uint64(limit)).Offset(filter.Offset)
	if filter.AfterID != nil {
		q = q.Where(sq.Gt{fileID: *filter.AfterID})
	}
	if filter.NameContains != "" {
		q = q.Where("strpos(lower("+fileOriginalName+"), lower(?)) > 0", filter.NameContains)
	}
	if filter.MIMEType != "" {
		q = q.Where("split_part("+fileMIMEType+", ';', 1) = ?", filter.MIMEType)
	}
	if filter.From != nil {
		q = q.Where(sq.GtOrEq{fileUploadedAt: *filter.From})
	}
	if filter.To != nil {
		q = q.Where(sq.Lt{fileUploadedAt: *filter.To})
	}

	var rows []fileRow
	if err := r.pool.Selectx(ctx, &rows, q); err != nil {
		return nil, fmt.Errorf("list file metadata: %w", err)
	}
	return toFiles(rows), nil
}

func (r *Repository) GetFileByID(ctx context.Context, id domain.FileID) (domain.File, error) {
	q := r.builder.Select(fileColumns...).From(fileTable).Where(sq.Eq{fileID: id, "ready": true})
	var row fileRow
	if err := r.pool.Getx(ctx, &row, q); err != nil {
		return domain.File{}, fmt.Errorf("get file metadata by ID: %w", err)
	}
	return row.toDomain(), nil
}

func (r *Repository) DeleteFiles(ctx context.Context, ids []domain.FileID) error {
	q := sq.Expr(`WITH deleted AS (
		DELETE FROM file_metadata WHERE id = ANY($1::bigint[]) RETURNING stored_file_name
	)
	INSERT INTO file_jobs (storage_id, operation, available_at)
	SELECT stored_file_name, 'delete', now() FROM deleted
	ON CONFLICT (storage_id) DO UPDATE
	SET operation = 'delete', available_at = now(), token = NULL`, ids)
	count, err := r.pool.ExecRows(ctx, q)
	if err != nil {
		return fmt.Errorf("delete metadata and enqueue storage removal: %w", err)
	}
	if count == 0 {
		return errs.NotFound
	}
	return nil
}

func (r *Repository) insertFiles(ctx context.Context, files []domain.Attributes) ([]domain.File, error) {
	q := r.builder.Insert(fileTable).Columns(fileInsertColumns...)
	for _, attributes := range files {
		q = q.Values(newFileRow(attributes).Values()...)
	}
	q = q.Suffix("RETURNING " + strings.Join(fileColumns, ", "))
	var rows []fileRow
	if err := r.pool.Selectx(ctx, &rows, q); err != nil {
		return nil, fmt.Errorf("insert file metadata: %w", err)
	}
	return toFiles(rows), nil
}
