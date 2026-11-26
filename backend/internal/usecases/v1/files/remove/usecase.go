package remove

import (
	"context"
	"errors"
	"fmt"
	"time"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/errs"
)

type Postgres interface {
	FindFiles(context.Context, []domain.FileID) ([]domain.File, error)
	DeleteFileMetadata(context.Context, domain.FileID) error
}

type FileStorage interface {
	Remove(string) error
}

type usecase struct {
	postgres Postgres
	storage  FileStorage
}

func New(postgres Postgres, storage FileStorage) Usecase {
	return &usecase{postgres: postgres, storage: storage}
}

func (u *usecase) DeleteFiles(ctx context.Context, in Input) (Output, error) {
	if err := in.Validate(); err != nil {
		return Output{}, err
	}
	files, err := u.postgres.FindFiles(ctx, in.IDs)
	if err != nil {
		return Output{}, err
	}

	names := make(map[domain.FileID]domain.StoredName, len(files))
	for _, file := range files {
		names[file.ID()] = file.Attributes().StoredName()
	}
	seen := make(map[domain.FileID]struct{}, len(in.IDs))
	out := Output{DeletedIDs: make([]domain.FileID, 0)}
	for _, id := range in.IDs {
		if _, duplicate := seen[id]; duplicate {
			continue
		}
		seen[id] = struct{}{}
		if err := u.deleteFile(ctx, id, names); err != nil {
			out.Failures = append(out.Failures, Failure{ID: id, Cause: err})
			continue
		}
		out.DeletedIDs = append(out.DeletedIDs, id)
	}
	return out, nil
}

func (u *usecase) deleteFile(ctx context.Context, id domain.FileID, names map[domain.FileID]domain.StoredName) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	name, exists := names[id]
	if !exists {
		return errs.NotFound
	}

	removeErr := u.storage.Remove(string(name))
	if removeErr != nil && !errors.Is(removeErr, errs.NotFound) {
		return fmt.Errorf("remove file content: %w", removeErr)
	}
	// Once disk content is gone, finish removing its metadata even if the client disconnected.
	finalizeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := u.postgres.DeleteFileMetadata(finalizeCtx, id); err != nil {
		return err
	}
	if removeErr != nil {
		return domain.ErrContentMissing
	}
	return nil
}
