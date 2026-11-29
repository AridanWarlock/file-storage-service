package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"filestorage/internal/adapter/postgres/queries"
	"filestorage/internal/domain"
	"filestorage/pkg/core"
	"filestorage/pkg/errs"
	"filestorage/pkg/postgres/poolx"
	"filestorage/pkg/sliceutils"
)

func (r *Repository) ListFileMeta(ctx context.Context, query domain.FileQuery, page core.Page) ([]domain.FileMeta, int64, error) {
	filter := queries.CountFileMetaParams{
		State:        string(domain.FileLoaded),
		NameContains: query.Filter.NameContains,
		MimeType:     query.Filter.MIMEType,
		UploadedFrom: query.Filter.From,
		UploadedTo:   query.Filter.To,
	}
	var total int64
	var rows []queries.FileMetadatum
	err := r.pool.ReadSnapshot(ctx, func(ctx context.Context) error {
		var err error
		total, err = r.queries.CountFileMeta(ctx, filter)
		if err != nil {
			return fmt.Errorf("count file metadata: %w", poolx.Translate(err))
		}
		if int64(page.Offset()) >= total {
			return nil
		}
		rows, err = r.queries.ListFileMeta(ctx, queries.ListFileMetaParams{
			State:        filter.State,
			NameContains: filter.NameContains,
			MimeType:     filter.MimeType,
			UploadedFrom: filter.UploadedFrom,
			UploadedTo:   filter.UploadedTo,
			SortBy:       string(query.Sort),
			SortOrder:    string(query.Order),
			PageLimit:    int64(page.Limit()),
			PageOffset:   int64(page.Offset()),
		})
		if err != nil {
			return fmt.Errorf("list file metadata: %w", poolx.Translate(err))
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return sliceutils.Map(rows, toFileMeta), total, nil
}

func (r *Repository) GetFileMetaByID(ctx context.Context, id int64) (domain.FileMeta, error) {
	row, err := r.queries.GetFileMetaByID(ctx, queries.GetFileMetaByIDParams{
		ID:    id,
		State: string(domain.FileLoaded),
	})
	if err != nil {
		return domain.FileMeta{}, fmt.Errorf("read file metadata by ID: %w", poolx.Translate(err))
	}
	return toFileMeta(row), nil
}

func (r *Repository) ListArchiveFileMeta(ctx context.Context, maxID, limit int64) ([]domain.FileMeta, error) {
	rows, err := r.queries.ListArchiveFileMeta(ctx, queries.ListArchiveFileMetaParams{
		State: string(domain.FileLoaded), MaxID: maxID, BatchSize: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list archive file metadata: %w", poolx.Translate(err))
	}
	return sliceutils.Map(rows, toFileMeta), nil
}

func (r *Repository) GetFileMetaByStorageID(ctx context.Context, id uuid.UUID) (domain.FileMeta, error) {
	row, err := r.queries.GetFileMetaByStorageID(ctx, id)
	if err != nil {
		return domain.FileMeta{}, fmt.Errorf("read file metadata by storage ID: %w", poolx.Translate(err))
	}
	return toFileMeta(row), nil
}

func (r *Repository) CreateFileMeta(ctx context.Context, file domain.FileMeta) (domain.FileMeta, error) {
	row, err := r.queries.CreateFileMeta(ctx, createFileMetaParams(file))
	if err != nil {
		return domain.FileMeta{}, fmt.Errorf("create file metadata: %w", poolx.Translate(err))
	}
	return toFileMeta(row), nil
}

func (r *Repository) ScheduleFileRemovals(ctx context.Context, ids []int64) ([]int64, error) {
	scheduled, err := r.queries.ScheduleFileRemovals(ctx, queries.ScheduleFileRemovalsParams{
		Ids:          ids,
		CurrentState: string(domain.FileLoaded),
		NextState:    string(domain.FileToDelete),
		Operation:    string(domain.FileRemoveContent),
	})
	if err != nil {
		return nil, fmt.Errorf("schedule file removals: %w", poolx.Translate(err))
	}
	return scheduled, nil
}

func (r *Repository) MarkFileLoaded(ctx context.Context, id uuid.UUID) error {
	count, err := r.queries.MarkFileLoaded(ctx, queries.MarkFileLoadedParams{
		StorageID:    id,
		CurrentState: string(domain.FileUploading),
		NextState:    string(domain.FileLoaded),
	})
	if err != nil {
		return fmt.Errorf("mark file loaded: %w", poolx.Translate(err))
	}
	if count != 1 {
		return errs.Conflict
	}
	return nil
}

func (r *Repository) DeleteFileMetaByStorageIDAndState(ctx context.Context, id uuid.UUID, state domain.FileState) error {
	if err := r.queries.DeleteFileMetaByStorageIDAndState(ctx, queries.DeleteFileMetaByStorageIDAndStateParams{
		StorageID: id,
		State:     string(state),
	}); err != nil {
		return fmt.Errorf("delete file metadata: %w", poolx.Translate(err))
	}
	return nil
}
