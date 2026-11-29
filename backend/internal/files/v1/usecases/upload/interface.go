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
		return &errs.RequestError{Cause: errs.InvalidInput, Detail: fmt.Sprintf("За один запрос можно загрузить до %d файлов.", cfg.MaxFiles)}
	}
	for i, part := range in.Files {
		if part.Size == 0 {
			return &errs.RequestError{Cause: errs.InvalidInput, Detail: fmt.Sprintf("Файл %d (%s) пуст.", i+1, part.Name)}
		}
		if part.Size > cfg.MaxFileBytes {
			return &errs.RequestError{Cause: errs.InvalidInput, Detail: fmt.Sprintf("Файл %d (%s) слишком большой. Размер одного файла — не более %s.", i+1, part.Name, formatSizeLimit(cfg.MaxFileBytes))}
		}
	}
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
