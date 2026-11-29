package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
	"filestorage/pkg/errs"
)

const fileMetaColumns = "id, original_file_name, stored_file_name, file_size, mime_type, upload_date, state"

func (r *Repository) ListFileMeta(ctx context.Context, query domain.FileQuery, limit core.PageLimit) ([]domain.FileMeta, int64, error) {
	where, args := filterFiles(query.Filter)
	var total int64
	var rows []fileMetaRow
	err := r.pool.ReadSnapshot(ctx, func(ctx context.Context) error {
		if err := r.pool.Getx(ctx, &total, "SELECT count(*) FROM file_metadata"+where, args...); err != nil {
			return fmt.Errorf("count file metadata: %w", err)
		}
		if query.Offset >= total {
			return nil
		}
		sql := fmt.Sprintf("SELECT %s FROM file_metadata%s ORDER BY %s LIMIT $%d OFFSET $%d",
			fileMetaColumns, where, orderFiles(query.Sort, query.Order), len(args)+1, len(args)+2)
		if err := r.pool.Selectx(ctx, &rows, sql, append(args, int64(limit), query.Offset)...); err != nil {
			return fmt.Errorf("list file metadata: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	files := make([]domain.FileMeta, 0, len(rows))
	for _, row := range rows {
		file, err := row.toDomain()
		if err != nil {
			return nil, 0, err
		}
		files = append(files, file)
	}
	return files, total, nil
}

func filterFiles(filter domain.FileQueryFilter) (string, []any) {
	where := " WHERE state = $1"
	args := []any{domain.FileLoaded}
	add := func(predicate string, value any) {
		args = append(args, value)
		where += fmt.Sprintf(predicate, len(args))
	}
	if filter.NameContains != "" {
		add(" AND strpos(lower(original_file_name), lower($%d)) > 0", filter.NameContains)
	}
	if filter.MIMEType != "" {
		add(" AND split_part(mime_type, ';', 1) = $%d", filter.MIMEType)
	}
	if filter.From != nil {
		add(" AND upload_date >= $%d", *filter.From)
	}
	if filter.To != nil {
		add(" AND upload_date < $%d", *filter.To)
	}
	return where, args
}

func orderFiles(sort domain.FileSort, order core.Order) string {
	column := "upload_date"
	switch sort {
	case domain.FileSortName:
		column = "original_file_name"
	case domain.FileSortSize:
		column = "file_size"
	}
	return fmt.Sprintf("%s, %s", core.OrderBy(column, order), core.OrderBy("id", order))
}

func (r *Repository) GetFileMetaByID(ctx context.Context, id int64) (domain.FileMeta, error) {
	return r.getFileMeta(ctx, "SELECT "+fileMetaColumns+" FROM file_metadata WHERE id = $1 AND state = $2", id, domain.FileLoaded)
}

func (r *Repository) GetFileMetaByStorageID(ctx context.Context, id uuid.UUID) (domain.FileMeta, error) {
	return r.getFileMeta(ctx, "SELECT "+fileMetaColumns+" FROM file_metadata WHERE stored_file_name = $1", id)
}

func (r *Repository) getFileMeta(ctx context.Context, sql string, args ...any) (domain.FileMeta, error) {
	var row fileMetaRow
	if err := r.pool.Getx(ctx, &row, sql, args...); err != nil {
		return domain.FileMeta{}, fmt.Errorf("read file metadata: %w", err)
	}
	return row.toDomain()
}

func (r *Repository) CreateFileMeta(ctx context.Context, file domain.FileMeta) (domain.FileMeta, error) {
	const sql = `INSERT INTO file_metadata (original_file_name, stored_file_name, file_size, mime_type, upload_date, state)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING ` + fileMetaColumns
	var row fileMetaRow
	row.fromDomain(file)
	if err := r.pool.Getx(ctx, &row, sql, row.OriginalName, row.StoredName, row.Size, row.MIMEType, row.UploadedAt, row.State); err != nil {
		return domain.FileMeta{}, fmt.Errorf("create file metadata: %w", err)
	}
	return row.toDomain()
}

func (r *Repository) MarkFilesToDelete(ctx context.Context, ids []int64) ([]uuid.UUID, error) {
	const sql = `UPDATE file_metadata SET state = $1 WHERE id = ANY($2) AND state = $3 RETURNING stored_file_name`
	var storedIDs []uuid.UUID
	if err := r.pool.Selectx(ctx, &storedIDs, sql, domain.FileToDelete, ids, domain.FileLoaded); err != nil {
		return nil, fmt.Errorf("mark file metadata for deletion: %w", err)
	}
	return storedIDs, nil
}

func (r *Repository) MarkFileLoaded(ctx context.Context, id uuid.UUID) error {
	const sql = `UPDATE file_metadata SET state = $1 WHERE stored_file_name = $2 AND state = $3`
	count, err := r.pool.ExecRows(ctx, sql, domain.FileLoaded, id, domain.FileUploading)
	if err != nil {
		return fmt.Errorf("mark file loaded: %w", err)
	}
	if count != 1 {
		return errs.Conflict
	}
	return nil
}

func (r *Repository) DeleteFileMetaByStorageIDAndState(ctx context.Context, id uuid.UUID, state domain.FileState) error {
	const sql = `DELETE FROM file_metadata WHERE stored_file_name = $1 AND state = $2`
	if err := r.pool.Execx(ctx, sql, id, state); err != nil {
		return fmt.Errorf("delete file metadata: %w", err)
	}
	return nil
}
