package upload

import (
	"context"
	"fmt"
	"io"
	"math"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
)

type Config struct {
	MaxFiles      int   `env:"UPLOAD_MAX_FILES" envDefault:"20"`
	MaxFileBytes  int64 `env:"UPLOAD_MAX_FILE_BYTES" envDefault:"268435456"`  // 256 MiB
	MaxBodyBytes  int64 `env:"UPLOAD_MAX_BODY_BYTES" envDefault:"1073741824"` // 1 GiB
	MaxConcurrent int   `env:"UPLOAD_MAX_CONCURRENT" envDefault:"2"`
}

func (c Config) Validate() error {
	if c.MaxFiles <= 0 || c.MaxFiles > 1000 || c.MaxFileBytes <= 0 ||
		c.MaxBodyBytes < c.MaxFileBytes || c.MaxBodyBytes == math.MaxInt64 ||
		c.MaxConcurrent <= 0 {
		return fmt.Errorf("%w: invalid upload limits", errs.InvalidInput)
	}
	return nil
}

type UploadFile struct {
	Name    string
	Size    int64
	Content io.Reader
	Err     error
}

type Input struct{ Files []UploadFile }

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
