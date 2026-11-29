package upload

import (
	"context"
	"fmt"
	"io"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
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

func (in Input) Validate(cfg Config) error {
	if len(in.Files) > cfg.MaxFiles {
		return fmt.Errorf("%w: too many files", errs.InvalidInput)
	}
	if err := validate.CheckStruct(in); err != nil {
		return err
	}
	for i, part := range in.Files {
		if part.Size > cfg.MaxFileBytes {
			return fmt.Errorf("%w: file %d exceeds the size limit", errs.InvalidInput, i+1)
		}
	}
	return nil
}

type FileResult struct {
	File  domain.FileMeta
	Name  string
	State domain.FileState
	Err   error
}

type Output struct{ Files []FileResult }

type Usecase interface {
	UploadFiles(ctx context.Context, in Input) (Output, error)
}
