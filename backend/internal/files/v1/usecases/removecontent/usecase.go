package removecontent

import (
	"context"

	"github.com/google/uuid"

	"filestorage/internal/domain"
	"filestorage/pkg/postgres/tx"
)

type Postgres interface {
	tx.Manager
	LockFileJob(ctx context.Context, id uuid.UUID, token *uuid.UUID) (bool, error)
	DeleteFileMetaByStorageIDAndState(ctx context.Context, id uuid.UUID, state domain.FileState) error
	DeleteFileJob(ctx context.Context, id uuid.UUID) error
}

type Storage interface {
	Remove(id uuid.UUID) error
}

type usecase struct {
	postgres Postgres
	storage  Storage
}

func New(postgres Postgres, storage Storage) Usecase {
	return &usecase{postgres: postgres, storage: storage}
}

func (u *usecase) RemoveContent(ctx context.Context, in Input) error {
	if err := in.Validate(); err != nil {
		return err
	}
	return u.postgres.InTransaction(ctx, func(ctx context.Context) error {
		owned, err := u.postgres.LockFileJob(ctx, in.StorageID, &in.LeaseToken)
		if err != nil || !owned {
			return err
		}
		if err := u.storage.Remove(in.StorageID); err != nil {
			return err
		}
		if err := u.postgres.DeleteFileMetaByStorageIDAndState(ctx, in.StorageID, domain.FileToDelete); err != nil {
			return err
		}
		return u.postgres.DeleteFileJob(ctx, in.StorageID)
	})
}
