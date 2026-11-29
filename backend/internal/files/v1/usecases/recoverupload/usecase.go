package recoverupload

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
	"filestorage/pkg/postgres/tx"
)

type Postgres interface {
	tx.Manager
	LockFileJob(ctx context.Context, id uuid.UUID, token *uuid.UUID) (bool, error)
	GetFileMetaByStorageID(ctx context.Context, id uuid.UUID) (domain.FileMeta, error)
	MarkFileLoaded(ctx context.Context, id uuid.UUID) error
	DeleteFileMetaByStorageIDAndState(ctx context.Context, id uuid.UUID, state domain.FileState) error
	DeleteFileJob(ctx context.Context, id uuid.UUID) error
}

type Storage interface {
	Verify(id uuid.UUID, expectedSize int64) (bool, error)
	Remove(id uuid.UUID) error
}

type usecase struct {
	postgres Postgres
	storage  Storage
}

func New(postgres Postgres, storage Storage) Usecase {
	return &usecase{postgres: postgres, storage: storage}
}

func (u *usecase) RecoverUpload(ctx context.Context, in Input) error {
	if err := in.Validate(); err != nil {
		return err
	}
	return u.postgres.InTransaction(ctx, func(ctx context.Context) error {
		owned, err := u.postgres.LockFileJob(ctx, in.StorageID, &in.LeaseToken)
		if err != nil || !owned {
			return err
		}
		if err := u.recoverContent(ctx, in.StorageID); err != nil {
			return err
		}
		return u.postgres.DeleteFileJob(ctx, in.StorageID)
	})
}

func (u *usecase) recoverContent(ctx context.Context, id uuid.UUID) error {
	file, err := u.postgres.GetFileMetaByStorageID(ctx, id)
	if errors.Is(err, errs.NotFound) {
		return u.storage.Remove(id)
	}
	if err != nil {
		return err
	}
	if file.State() != domain.FileUploading {
		return nil
	}
	complete, err := u.storage.Verify(id, file.Size())
	if err != nil {
		return err
	}
	if complete {
		return u.postgres.MarkFileLoaded(ctx, id)
	}
	if err := u.storage.Remove(id); err != nil {
		return err
	}
	return u.postgres.DeleteFileMetaByStorageIDAndState(ctx, id, domain.FileUploading)
}
