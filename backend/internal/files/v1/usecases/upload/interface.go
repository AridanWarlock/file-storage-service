package upload

import (
	"context"
	"io"

	"filestorage/internal/domain"
	"filestorage/pkg/validate"
)

type Part struct {
	Name    string    `validate:"required"`
	Size    int64     `validate:"gt=0"`
	Content io.Reader `validate:"required"`
}

type Input struct {
	Files []Part `validate:"required,min=1,dive"`
}

func (in Input) Validate() error {
	return validate.CheckStruct(in)
}

type FileResult struct {
	ID    int64
	Name  string
	State domain.FileState
	Err   error
}

type Output struct{ Files []FileResult }

type Usecase interface {
	UploadFiles(ctx context.Context, in Input) (Output, error)
}
