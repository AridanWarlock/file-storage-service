package upload

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
	"filestorage/pkg/postgres/tx"
)

const (
	writeTimeout = 2 * time.Minute
	// Recovery starts after the write deadline and a grace period for finalization.
	recoveryDelay = writeTimeout + time.Minute
)

type Postgres interface {
	tx.Manager
	CreateFileMeta(ctx context.Context, file domain.FileMeta) (domain.FileMeta, error)
	EnqueueFileJobs(ctx context.Context, jobs []domain.FileJob) error
	LockFileJob(ctx context.Context, id uuid.UUID, token *uuid.UUID) (bool, error)
	MarkFileLoaded(ctx context.Context, id uuid.UUID) error
	DeleteFileJob(ctx context.Context, id uuid.UUID) error
	ExpediteUpload(ctx context.Context, id uuid.UUID) error
}

type Storage interface {
	Write(ctx context.Context, id uuid.UUID, input io.Reader, expectedSize int64) error
}

type usecase struct {
	postgres Postgres
	storage  Storage
}

func New(postgres Postgres, storage Storage) Usecase {
	return &usecase{postgres: postgres, storage: storage}
}

type preparedFile struct {
	meta    domain.FileMeta
	content io.Reader
}

type invalidFileError struct {
	number int
	name   string
	cause  error
}

func (e *invalidFileError) Error() string {
	return fmt.Sprintf("prepare file %d: %v", e.number, e.cause)
}

func (e *invalidFileError) Unwrap() error { return e.cause }

func (u *usecase) UploadFiles(ctx context.Context, in Input) (Output, error) {
	if err := in.Validate(); err != nil {
		return Output{}, err
	}
	files, err := prepareFiles(ctx, in.Files)
	if err != nil {
		return Output{}, err
	}
	if err := ctx.Err(); err != nil {
		return Output{}, err
	}

	out := Output{Files: make([]FileResult, 0, len(files))}
	for _, file := range files {
		out.Files = append(out.Files, u.uploadFile(ctx, file))
	}
	return out, nil
}

func prepareFiles(ctx context.Context, parts []Part) ([]preparedFile, error) {
	files := make([]preparedFile, 0, len(parts))
	for i, part := range parts {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		reader := bufio.NewReader(part.Content)
		meta, err := prepareMeta(strings.TrimSpace(part.Name), part.Size, reader)
		if errors.Is(err, errs.InvalidInput) {
			return nil, &invalidFileError{number: i + 1, name: part.Name, cause: err}
		}
		if err != nil {
			return nil, fmt.Errorf("prepare file %d: %w", i+1, err)
		}
		files = append(files, preparedFile{meta: meta, content: reader})
	}
	return files, nil
}

func (u *usecase) uploadFile(ctx context.Context, file preparedFile) FileResult {
	result := FileResult{Name: file.meta.OriginalName()}
	if err := ctx.Err(); err != nil {
		result.Err = err
		return result
	}
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	saved, err := u.reserve(ctx, file.meta)
	if err != nil {
		result.Err = err
		return result
	}
	result.ID = saved.ID()
	result.State = domain.FileUploading

	if err := u.writeAndComplete(ctx, saved, file.content); err != nil {
		result.Err = errors.Join(err, u.expedite(ctx, saved.StoredName()))
		return result
	}
	result.State = domain.FileLoaded
	return result
}

func prepareMeta(name string, size int64, reader *bufio.Reader) (domain.FileMeta, error) {
	header, err := reader.Peek(int(min(size, 512)))
	if errors.Is(err, io.EOF) {
		return domain.FileMeta{}, fmt.Errorf("%w: file content is shorter than declared", errs.InvalidInput)
	}
	if err != nil {
		return domain.FileMeta{}, fmt.Errorf("read file header: %w", err)
	}
	return domain.NewFileMeta(domain.FileMetaInput{
		OriginalName: name,
		StoredName:   uuid.New(),
		Size:         size,
		MIMEType:     http.DetectContentType(header),
		UploadedAt:   time.Now().UTC(),
		State:        domain.FileUploading,
	})
}

func (u *usecase) reserve(ctx context.Context, file domain.FileMeta) (domain.FileMeta, error) {
	job := domain.NewFileJob(domain.FileJobInput{
		StorageID:   file.StoredName(),
		Operation:   domain.FileRecoverUpload,
		AvailableAt: time.Now().Add(recoveryDelay),
	})
	var saved domain.FileMeta
	err := u.postgres.InTransaction(ctx, func(ctx context.Context) error {
		var err error
		saved, err = u.postgres.CreateFileMeta(ctx, file)
		if err != nil {
			return err
		}
		return u.postgres.EnqueueFileJobs(ctx, []domain.FileJob{job})
	})
	if err != nil {
		return domain.FileMeta{}, fmt.Errorf("reserve upload: %w", err)
	}
	return saved, nil
}

func (u *usecase) writeAndComplete(ctx context.Context, file domain.FileMeta, reader io.Reader) error {
	id := file.StoredName()
	if err := u.storage.Write(ctx, id, reader, file.Size()); err != nil {
		return fmt.Errorf("write upload: %w", err)
	}
	return u.postgres.InTransaction(ctx, func(ctx context.Context) error {
		owned, err := u.postgres.LockFileJob(ctx, id, nil)
		if err != nil {
			return err
		}
		if !owned {
			return errs.Conflict
		}
		if err := u.postgres.MarkFileLoaded(ctx, id); err != nil {
			return err
		}
		return u.postgres.DeleteFileJob(ctx, id)
	})
}

func (u *usecase) expedite(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return u.postgres.ExpediteUpload(ctx, id)
}
