package upload

import (
	"context"
	"io"
	"iter"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/validate"
)

const (
	MaxFiles     = 10
	MaxFileBytes = 20 << 20
)

type File struct {
	Name    string
	Content io.Reader
}

type Input struct {
	Files iter.Seq2[File, error]
}

func (in Input) Validate() error {
	return validate.V(in.Files != nil, "files are required")
}

type Output struct {
	Files []domain.File
}

type Usecase interface {
	UploadFiles(context.Context, Input) (Output, error)
}
