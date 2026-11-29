package download

import (
	"context"
	"fmt"
	"io"

	"github.com/google/uuid"

	"filestorage/internal/domain"
)

type Postgres interface {
	GetFileMetaByID(ctx context.Context, id int64) (domain.FileMeta, error)
}

type Storage interface {
	Open(id uuid.UUID) (io.ReadSeekCloser, error)
}

type usecase struct {
	postgres Postgres
	storage  Storage
}

func New(postgres Postgres, storage Storage) Usecase {
	return &usecase{postgres: postgres, storage: storage}
}

func (u *usecase) DownloadFile(ctx context.Context, in Input) (Output, error) {
	if err := in.Validate(); err != nil {
		return Output{}, err
	}
	file, err := u.postgres.GetFileMetaByID(ctx, in.ID)
	if err != nil {
		return Output{}, fmt.Errorf("get file metadata: %w", err)
	}
	content, err := u.storage.Open(file.StoredName())
	if err != nil {
		return Output{}, fmt.Errorf("open file from storage: %w", err)
	}
	return Output{File: file, Content: content}, nil
}
