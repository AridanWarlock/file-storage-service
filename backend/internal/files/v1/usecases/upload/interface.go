package upload

import (
	"context"
	"fmt"
	"io"

	"github.com/go-playground/validator/v10"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
	"filestorage/pkg/validate"
)

type Part struct {
	Name    string    `validate:"required"`
	Size    int64     `validate:"gt=0"`
	Content io.Reader `validate:"required"`
	Err     error     `validate:"-"`
}

type Input struct {
	Files []Part `validate:"required,min=1,dive"`
}

func (in Input) Validate(cfg Config) (map[int]error, error) {
	if len(in.Files) > cfg.MaxFiles {
		return nil, errs.TooLarge
	}
	err := validate.V.Struct(in)
	if err == nil {
		return nil, nil
	}
	failures, ok := err.(validator.ValidationErrors)
	if !ok {
		return nil, validate.Check(err)
	}
	partErrors := make(map[int]error)
	for _, failure := range failures {
		var index int
		if _, err := fmt.Sscanf(failure.StructNamespace(), "Input.Files[%d]", &index); err != nil {
			return nil, validate.Check(failure)
		}
		if partErrors[index] == nil {
			partErrors[index] = validate.Check(failure)
		}
	}
	return partErrors, nil
}

func (p Part) Validate(cfg Config) error {
	if p.Err != nil {
		return p.Err
	}
	if p.Size > cfg.MaxFileBytes {
		return errs.TooLarge
	}
	return nil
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
