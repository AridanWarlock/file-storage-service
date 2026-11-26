package download

import (
	"context"
	"io"

	"filestorage/internal/domain"
)

type Input struct {
	ID domain.FileID
}

func (in Input) Validate() error {
	return in.ID.Validate()
}

type Output struct {
	File    domain.File
	Content io.ReadSeekCloser
}

type Usecase interface {
	DownloadFile(ctx context.Context, in Input) (Output, error)
}
