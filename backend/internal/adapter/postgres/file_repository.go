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
		MIMEType:     query.Filter.MIMEType,
		UploadedFrom: query.Filter.From,
		UploadedTo:   query.Filter.To,
	}
	var total int64
	var rows []queries.FileMeta
	err := r.pool.ReadSnapshot(ctx, func(ctx context.Context) error {
		q := r.queries(ctx)
		var err error
		total, err = q.CountFileMeta(ctx, filter)
		if err != nil {
			return fmt.Errorf("count file metadata: %w", poolx.Translate(err))
		}
		if int64(page.Offset()) >= total {
			return nil
		}
		rows, err = q.ListFileMeta(ctx, queries.ListFileMetaParams{
			State:        filter.State,
			NameContains: filter.NameContains,
			MIMEType:     filter.MIMEType,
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
	ctx, cancel := r.pool.QueryContext(ctx)
	defer cancel()
	row, err := r.queries(ctx).GetFileMetaByID(ctx, queries.GetFileMetaByIDParams{
		ID:    id,
		State: string(domain.FileLoaded),
	})
	if err != nil {
		return domain.FileMeta{}, fmt.Errorf("read file metadata by ID: %w", poolx.Translate(err))
	}
	return toFileMeta(row), nil
}

func (r *Repository) GetFileMetaByStorageID(ctx context.Context, id uuid.UUID) (domain.FileMeta, error) {
	ctx, cancel := r.pool.QueryContext(ctx)
	defer cancel()
	row, err := r.queries(ctx).GetFileMetaByStorageID(ctx, id)
	if err != nil {
		return domain.FileMeta{}, fmt.Errorf("read file metadata by storage ID: %w", poolx.Translate(err))
	}
	return toFileMeta(row), nil
}

func (r *Repository) CreateFileMeta(ctx context.Context, file domain.FileMeta) (domain.FileMeta, error) {
	ctx, cancel := r.pool.QueryContext(ctx)
	defer cancel()
	row, err := r.queries(ctx).CreateFileMeta(ctx, createFileMetaParams(file))
	if err != nil {
		return domain.FileMeta{}, fmt.Errorf("create file metadata: %w", poolx.Translate(err))
	}
	return toFileMeta(row), nil
}

func (r *Repository) MarkFilesToDelete(ctx context.Context, ids []int64) ([]uuid.UUID, error) {
	ctx, cancel := r.pool.QueryContext(ctx)
	defer cancel()
	storageIDs, err := r.queries(ctx).MarkFilesToDelete(ctx, queries.MarkFilesToDeleteParams{
		IDs:          ids,
		CurrentState: string(domain.FileLoaded),
		NextState:    string(domain.FileToDelete),
	})
	if err != nil {
		return nil, fmt.Errorf("mark file metadata for deletion: %w", poolx.Translate(err))
	}
	return storageIDs, nil
}

func (r *Repository) MarkFileLoaded(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := r.pool.QueryContext(ctx)
	defer cancel()
	count, err := r.queries(ctx).MarkFileLoaded(ctx, queries.MarkFileLoadedParams{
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
	ctx, cancel := r.pool.QueryContext(ctx)
	defer cancel()
	if err := r.queries(ctx).DeleteFileMetaByStorageIDAndState(ctx, queries.DeleteFileMetaByStorageIDAndStateParams{
		StorageID: id,
		State:     string(state),
	}); err != nil {
		return fmt.Errorf("delete file metadata: %w", poolx.Translate(err))
	}
	return nil
}
