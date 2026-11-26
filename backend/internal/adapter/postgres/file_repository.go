package postgres

import (
	"context"
	"fmt"
	"strings"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/core"
)

func (r *Repository) AddFiles(ctx context.Context, files []domain.Attributes) ([]domain.File, error) {
	if len(files) == 0 {
		return []domain.File{}, nil
	}
	query := r.builder.Insert(fileTable).Columns(fileInsertColumns...)
	for _, attributes := range files {
		query = query.Values(newFileRow(attributes).Values()...)
	}
	query = query.Suffix("RETURNING " + strings.Join(fileColumns, ", "))

	result := make([]domain.File, 0, len(files))
	err := r.pool.InTransaction(ctx, func(ctx context.Context) error {
		var rows []fileRow
		if err := r.pool.Selectx(ctx, &rows, query); err != nil {
			return fmt.Errorf("insert file metadata: %w", err)
		}
		byName := make(map[uuid.UUID]fileRow, len(rows))
		for _, row := range rows {
			byName[row.StoredName] = row
		}
		// The HTTP response follows the multipart order.
		for _, attributes := range files {
			row, ok := byName[attributes.StoredName()]
			if !ok {
				return fmt.Errorf("insert file metadata: expected stored name is missing from RETURNING")
			}
			result = append(result, row.file())
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *Repository) ListFiles(
	ctx context.Context,
	after *domain.FileID,
	limit *core.PageLimit,
) ([]domain.File, error) {
	query := r.builder.Select(fileColumns...).From(fileTable).OrderBy(fileID)
	if after != nil {
		query = query.Where(sq.Gt{fileID: int64(*after)})
	}
	if limit != nil {
		query = query.Limit(uint64(*limit))
	}
	files, err := r.selectFiles(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list file metadata: %w", err)
	}
	return files, nil
}

func (r *Repository) FindFile(ctx context.Context, id domain.FileID) (domain.File, error) {
	query := r.builder.Select(fileColumns...).From(fileTable).Where(sq.Eq{fileID: int64(id)})
	var row fileRow
	if err := r.pool.Getx(ctx, &row, query); err != nil {
		return domain.File{}, fmt.Errorf("find file metadata: %w", err)
	}
	return row.file(), nil
}

func (r *Repository) FindFiles(ctx context.Context, ids []domain.FileID) ([]domain.File, error) {
	query := r.builder.Select(fileColumns...).From(fileTable).Where(sq.Eq{fileID: ids})
	files, err := r.selectFiles(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("find file metadata by IDs: %w", err)
	}
	return files, nil
}

func (r *Repository) selectFiles(ctx context.Context, query sq.SelectBuilder) ([]domain.File, error) {
	var rows []fileRow
	if err := r.pool.Selectx(ctx, &rows, query); err != nil {
		return nil, err
	}
	files := make([]domain.File, len(rows))
	for i, row := range rows {
		files[i] = row.file()
	}
	return files, nil
}

func (r *Repository) DeleteFileMetadata(ctx context.Context, id domain.FileID) error {
	query := r.builder.Delete(fileTable).Where(sq.Eq{fileID: int64(id)})
	if err := r.pool.Execx(ctx, query); err != nil {
		return fmt.Errorf("delete file metadata: %w", err)
	}
	return nil
}
