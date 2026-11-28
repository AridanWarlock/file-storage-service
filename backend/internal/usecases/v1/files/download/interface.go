package download

import (
	"context"
	"io"

	"filestorage/internal/domain"
	"filestorage/pkg/validate"
)

type Input struct {
	ID int64
}

func (in Input) Validate() error {
	return validate.Check(validate.V.Var(in.ID, "gt=0"))
}

type Output struct {
	File    domain.FileMeta
	Content io.ReadSeekCloser
}

type Usecase interface {
	DownloadFile(ctx context.Context, in Input) (Output, error)
}
