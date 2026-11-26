package upload

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"time"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/errs"
	"file-storage-service/pkg/fileservice"
)

type Postgres interface {
	AddFiles(context.Context, []domain.Attributes) ([]domain.File, error)
}

type FileStorage interface {
	Write(context.Context, string, io.Reader, int64) (fileservice.Content, error)
	Remove(string) error
}

type usecase struct {
	postgres Postgres
	storage  FileStorage
}

func New(postgres Postgres, storage FileStorage) Usecase {
	return &usecase{postgres: postgres, storage: storage}
}

func (u *usecase) UploadFiles(ctx context.Context, in Input) (_ Output, err error) {
	if err := in.Validate(); err != nil {
		return Output{}, err
	}

	var written []domain.StoredName
	defer func() {
		// A failed commit response can still mean PostgreSQL committed the rows.
		if err == nil || errors.Is(err, errs.CommitUnknown) {
			return
		}
		for _, name := range written {
			if cleanupErr := u.storage.Remove(string(name)); cleanupErr != nil && !errors.Is(cleanupErr, errs.NotFound) {
				err = errors.Join(err, fmt.Errorf("clean up uncommitted upload: %w", cleanupErr))
			}
		}
	}()

	var files []domain.Attributes
	for input, readErr := range in.Files {
		if readErr != nil {
			return Output{}, readErr
		}
		if len(files) == MaxFiles {
			return Output{}, fmt.Errorf("%w: too many files", errs.TooLarge)
		}
		if input.Content == nil {
			return Output{}, fmt.Errorf("%w: uploaded file has no content stream", errs.InvalidInput)
		}
		if err := domain.ValidateOriginalName(input.Name); err != nil {
			return Output{}, err
		}

		name := newStoredName()
		content, err := u.storage.Write(ctx, string(name), input.Content, MaxFileBytes)
		if err != nil {
			return Output{}, fmt.Errorf("store uploaded file: %w", err)
		}
		written = append(written, name)
		attributes, err := domain.NewAttributes(domain.AttributesInput{
			OriginalName: input.Name,
			StoredName:   name,
			Size:         content.Size,
			MIMEType:     content.MIMEType,
			UploadedAt:   time.Now(),
		})
		if err != nil {
			return Output{}, fmt.Errorf("create metadata for stored content: %w", err)
		}
		files = append(files, attributes)
	}

	if len(files) == 0 {
		return Output{}, fmt.Errorf("%w: at least one file is required", errs.InvalidInput)
	}
	result, err := u.postgres.AddFiles(ctx, files)
	if err != nil {
		return Output{}, err
	}
	return Output{Files: result}, nil
}

func newStoredName() domain.StoredName {
	var random [16]byte
	rand.Read(random[:])
	return domain.StoredName(hex.EncodeToString(random[:]))
}
