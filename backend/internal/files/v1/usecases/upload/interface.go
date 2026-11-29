package upload

import (
	"context"
	"io"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
	"filestorage/pkg/validate"
)

type Part struct {
	Name    string    `validate:"required"`
	Size    int64     `validate:"gt=0"`
	Content io.Reader `validate:"required"`
	Err     error
}

type Input struct {
	Files []Part `validate:"required,min=1"`
}

func (in Input) Validate(cfg Config) error {
	if len(in.Files) > cfg.MaxFiles {
		return errs.TooLarge
	}
	return validate.CheckStruct(in)
}

func (p Part) Validate(cfg Config) error {
	if p.Err != nil {
		return p.Err
	}
	if p.Size > cfg.MaxFileBytes {
		return errs.TooLarge
	}
	return validate.CheckStruct(p)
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
