package postgres

import (
	"context"
	"fmt"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/core"
	"file-storage-service/pkg/postgres"
)

func (r *Repository) AddFiles(ctx context.Context, files []domain.Attributes) ([]domain.File, error) {
	const insert = "INSERT INTO " + fileTable + " (" + fileContentColumns + ") " +
		"VALUES ($1, $2, $3, $4, $5) RETURNING " + fileColumns
	result := make([]domain.File, 0, len(files))
	err := r.client.InTransaction(ctx, func(ctx context.Context) error {
		return r.client.Query(ctx, func(ctx context.Context, q postgres.Querier) error {
			for _, attributes := range files {
				row := newFileRow(attributes)
				file, err := scanFile(q.QueryRow(ctx, insert, row.Values()...))
				if err != nil {
					return fmt.Errorf("insert file metadata: %w", err)
				}
				result = append(result, file)
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *Repository) ListFiles(
	ctx context.Context, after *domain.FileID, limit *core.PageLimit,
) ([]domain.File, error) {
	const query = "SELECT " + fileColumns + " FROM " + fileTable +
		" WHERE ($1::bigint IS NULL OR " + fileID + " > $1)" +
		" ORDER BY " + fileID + " LIMIT $2"
	files, err := r.queryFiles(ctx, query, after, limit)
	if err != nil {
		return nil, fmt.Errorf("list file metadata: %w", err)
	}
	return files, nil
}

func (r *Repository) FindFile(ctx context.Context, id domain.FileID) (domain.File, error) {
	const query = "SELECT " + fileColumns + " FROM " + fileTable + " WHERE " + fileID + " = $1"
	var file domain.File
	err := r.client.Query(ctx, func(ctx context.Context, q postgres.Querier) error {
		var err error
		file, err = scanFile(q.QueryRow(ctx, query, int64(id)))
		return err
	})
	if err != nil {
		return domain.File{}, fmt.Errorf("find file metadata: %w", err)
	}
	return file, nil
}

func (r *Repository) FindFiles(ctx context.Context, ids []domain.FileID) ([]domain.File, error) {
	const query = "SELECT " + fileColumns + " FROM " + fileTable + " WHERE " + fileID + " = ANY($1)"
	values := make([]int64, 0, len(ids))
	for _, id := range ids {
		values = append(values, int64(id))
	}
	files, err := r.queryFiles(ctx, query, values)
	if err != nil {
		return nil, fmt.Errorf("find file metadata by IDs: %w", err)
	}
	return files, nil
}

func (r *Repository) queryFiles(ctx context.Context, query string, args ...any) ([]domain.File, error) {
	var files []domain.File
	err := r.client.Query(ctx, func(ctx context.Context, q postgres.Querier) error {
		rows, err := q.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			file, err := scanFile(rows)
			if err != nil {
				return err
			}
			files = append(files, file)
		}
		return rows.Err()
	})
	return files, err
}

func (r *Repository) DeleteFileMetadata(ctx context.Context, id domain.FileID) error {
	const query = "DELETE FROM " + fileTable + " WHERE " + fileID + " = $1"
	return r.client.Query(ctx, func(ctx context.Context, q postgres.Querier) error {
		if _, err := q.Exec(ctx, query, int64(id)); err != nil {
			return fmt.Errorf("delete file metadata: %w", err)
		}
		return nil
	})
}
