package download

import (
	"context"
	"fmt"
	"io"

	"github.com/google/uuid"

	"filestorage/internal/domain"
)

type Postgres interface {
	GetFileByID(ctx context.Context, id domain.FileID) (domain.File, error)
}

type Volume interface {
	Open(id uuid.UUID) (io.ReadSeekCloser, error)
}

type usecase struct {
	postgres Postgres
	volume   Volume
}

func New(postgres Postgres, volume Volume) Usecase {
	return &usecase{postgres: postgres, volume: volume}
}

func (u *usecase) DownloadFile(ctx context.Context, in Input) (Output, error) {
	if err := in.Validate(); err != nil {
		return Output{}, err
	}
	file, err := u.postgres.GetFileByID(ctx, in.ID)
	if err != nil {
		return Output{}, fmt.Errorf("get downloadable file: %w", err)
	}
	content, err := u.volume.Open(file.Attributes().StoredName())
	if err != nil {
		return Output{}, fmt.Errorf("open downloadable file: %w", err)
	}
	return Output{File: file, Content: content}, nil
}
