package download

import (
	"context"
	"io"

	"file-storage-service/internal/domain"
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
	DownloadFile(context.Context, Input) (Output, error)
}
