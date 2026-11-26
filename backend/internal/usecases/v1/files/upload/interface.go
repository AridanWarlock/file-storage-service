package upload

import (
	"context"
	"io"

	"filestorage/internal/domain"
	"filestorage/pkg/validate"
)

const (
	MaxFiles     = 10
	MaxFileBytes = 20 << 20 // 20 MiB per file.
)

type File struct {
	Name    string
	Content io.Reader
}

type Input struct {
	Files []File
}

func (in Input) Validate() error {
	return validate.Check(validate.V.Var(in.Files, "min=1,max=10"))
}

type Output struct {
	Files []domain.File
}

type Usecase interface {
	UploadFiles(ctx context.Context, in Input) (Output, error)
}
