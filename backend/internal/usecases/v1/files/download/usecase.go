package download

import (
	"context"
	"io"

	"file-storage-service/internal/domain"
)

type Postgres interface {
	FindFile(context.Context, domain.FileID) (domain.File, error)
}

type FileStorage interface {
	Open(string) (io.ReadSeekCloser, error)
}

type usecase struct {
	postgres Postgres
	storage  FileStorage
}

func New(postgres Postgres, storage FileStorage) Usecase {
	return &usecase{postgres: postgres, storage: storage}
}

func (u *usecase) DownloadFile(ctx context.Context, in Input) (Output, error) {
	if err := in.Validate(); err != nil {
		return Output{}, err
	}
	file, err := u.postgres.FindFile(ctx, in.ID)
	if err != nil {
		return Output{}, err
	}
	content, err := u.storage.Open(file.Attributes().StoredName().String())
	if err != nil {
		return Output{}, err
	}
	return Output{File: file, Content: content}, nil
}
