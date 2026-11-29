package download

import (
	"context"
	"io"

	"filestorage/internal/domain"
	"filestorage/pkg/validate"
)

type Input struct {
	ID int64 `validate:"gt=0"`
}

func (in Input) Validate() error {
	return validate.CheckStruct(in)
}

type Output struct {
	File    domain.FileMeta
	Content io.ReadSeekCloser
}

type Usecase interface {
	DownloadFile(ctx context.Context, in Input) (Output, error)
}
