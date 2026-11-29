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
	Name    string
	Size    int64     `validate:"gte=0"`
	Content io.Reader `validate:"required"`
	Err     error
}

type Input struct{ Files []Part }

func (in Input) Validate(cfg Config) error {
	if len(in.Files) == 0 {
		return fmt.Errorf("%w: at least one file is required", errs.InvalidInput)
	}
	if len(in.Files) > cfg.MaxFiles {
		return errs.TooLarge
	}
	return nil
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
	Name  string
	ID    int64
	State domain.FileState
	Err   error
}

type Output struct{ Files []FileResult }

type Usecase interface {
	UploadFiles(ctx context.Context, in Input) (Output, error)
}
