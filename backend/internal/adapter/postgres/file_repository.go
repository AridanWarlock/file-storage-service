package postgres

import (
	"context"
	"fmt"
	"strings"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
	"filestorage/pkg/errs"
	"filestorage/pkg/sliceutils"
)

func (r *Repository) ListFiles(ctx context.Context, query domain.FileQuery, limit core.PageLimit) ([]domain.FileMeta, error) {
	column := fileUploadedAt
	switch query.Sort {
	case domain.FileSortName:
		column = fileOriginalName
	case domain.FileSortSize:
		column = fileSize
	}
	q := r.builder.Select(fileColumns...).From(fileTable).
		Where(sq.Eq{fileState: domain.FileLoaded}).
		OrderBy(core.OrderBy(column, query.Order), core.OrderBy(fileID, query.Order)).
		Limit(limit)
	if cursor := query.After; cursor != nil {
		op := ">"
		if query.Order == core.Desc {
			op = "<"
		}
		var value any = cursor.UploadedAt
		switch query.Sort {
		case domain.FileSortName:
			value = cursor.Name
		case domain.FileSortSize:
			value = cursor.Size
		}
		q = q.Where("("+column+", "+fileID+") "+op+" (?, ?)", value, cursor.ID)
	}
	q = filterFiles(q, query.Filter)

	var rows []fileRow
	if err := r.pool.Selectx(ctx, &rows, q); err != nil {
		return nil, fmt.Errorf("list file metadata: %w", err)
	}
	return sliceutils.Map(rows, fileRow.toDomain), nil
}

func filterFiles(q sq.SelectBuilder, filter domain.FileQueryFilter) sq.SelectBuilder {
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
	return q
}

func (r *Repository) GetFileByID(ctx context.Context, id int64) (domain.FileMeta, error) {
	return r.getFile(ctx, sq.Eq{fileID: id, fileState: domain.FileLoaded})
}

func (r *Repository) GetFileByStorageID(ctx context.Context, id uuid.UUID) (domain.FileMeta, error) {
	return r.getFile(ctx, sq.Eq{fileStoredName: id})
}

func (r *Repository) getFile(ctx context.Context, where sq.Eq) (domain.FileMeta, error) {
	q := r.builder.Select(fileColumns...).From(fileTable).Where(where)
	var row fileRow
	if err := r.pool.Getx(ctx, &row, q); err != nil {
		return domain.FileMeta{}, fmt.Errorf("get file metadata: %w", err)
	}
	return row.toDomain(), nil
}

func (r *Repository) CreateFile(ctx context.Context, in domain.FileMetaInput) (domain.FileMeta, error) {
	q := r.builder.Insert(fileTable).Columns(fileInsertColumns...).
		Values(in.OriginalName, in.StoredName, in.Size, in.MIMEType, in.UploadedAt, in.State, in.ExpiresAt).
		Suffix("RETURNING " + strings.Join(fileColumns, ", "))
	var row fileRow
	if err := r.pool.Getx(ctx, &row, q); err != nil {
		return domain.FileMeta{}, fmt.Errorf("create file metadata: %w", err)
	}
	return row.toDomain(), nil
}

func (r *Repository) MarkFilesToDelete(ctx context.Context, ids []int64) ([]uuid.UUID, error) {
	q := r.builder.Update(fileTable).
		Set(fileState, domain.FileToDelete).
		Where(sq.Eq{fileID: ids, fileState: domain.FileLoaded}).
		Suffix("RETURNING " + fileStoredName)
	var storedIDs []uuid.UUID
	if err := r.pool.Selectx(ctx, &storedIDs, q); err != nil {
		return nil, fmt.Errorf("mark file metadata for deletion: %w", err)
	}
	return storedIDs, nil
}

func (r *Repository) MarkFileLoaded(ctx context.Context, id uuid.UUID) error {
	q := r.builder.Update(fileTable).
		Set(fileState, domain.FileLoaded).
		Set(fileExpiresAt, nil).
		Where(sq.Eq{fileStoredName: id, fileState: domain.FileUploading})
	count, err := r.pool.ExecRows(ctx, q)
	if err != nil {
		return fmt.Errorf("mark file loaded: %w", err)
	}
	if count != 1 {
		return errs.Conflict
	}
	return nil
}

func (r *Repository) DeleteFileByStorageID(ctx context.Context, id uuid.UUID, state domain.FileState) error {
	q := r.builder.Delete(fileTable).Where(sq.Eq{fileStoredName: id, fileState: state})
	if err := r.pool.Execx(ctx, q); err != nil {
		return fmt.Errorf("delete file metadata: %w", err)
	}
	return nil
}
