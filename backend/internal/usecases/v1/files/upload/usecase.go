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
	"filestorage/pkg/filestorage"
	"filestorage/pkg/telemetry"
)

// The job becomes eligible after the writing deadline and an extra minute for finalization.
const writeTimeout = 2 * time.Minute
const reservationDuration = writeTimeout + time.Minute

type Postgres interface {
	InTransaction(ctx context.Context, fn func(ctx context.Context) error) error
	CreateFile(ctx context.Context, in domain.FileMetaInput) (domain.FileMeta, error)
	EnqueueFileJobs(ctx context.Context, ids []uuid.UUID, operation domain.FileOperation, availableAt time.Time) error
	LockFileJob(ctx context.Context, id uuid.UUID, token *uuid.UUID) (bool, error)
	MarkFileLoaded(ctx context.Context, id uuid.UUID) error
	DeleteFileJob(ctx context.Context, id uuid.UUID) error
	ExpediteUpload(ctx context.Context, id uuid.UUID) error
}

type Storage interface {
	Stage(ctx context.Context, id uuid.UUID, input io.Reader, limit int64) (filestorage.Content, error)
	Publish(id uuid.UUID) error
}

type usecase struct {
	postgres Postgres
	storage  Storage
	cfg      Config
}

func New(postgres Postgres, storage Storage, cfg Config) Usecase {
	return &usecase{postgres: postgres, storage: storage, cfg: cfg}
}

func (u *usecase) UploadFiles(ctx context.Context, in Input) (Output, error) {
	if len(in.Files) == 0 {
		return Output{}, fmt.Errorf("%w: at least one file is required", errs.InvalidInput)
	}
	if len(in.Files) > u.cfg.MaxFiles {
		return Output{}, errs.TooLarge
	}
	out := Output{Files: make([]FileResult, 0, len(in.Files))}
	for _, file := range in.Files {
		if err := ctx.Err(); err != nil {
			return Output{}, err
		}
		out.Files = append(out.Files, u.uploadFile(ctx, file))
	}
	return out, nil
}

func (u *usecase) uploadFile(ctx context.Context, file UploadFile) (result FileResult) {
	ctx, span := telemetry.Start(ctx, "upload file")
	defer func() { telemetry.End(span, result.Err) }()
	result.Name = strings.TrimSpace(file.Name)
	if file.Err != nil {
		result.Err = file.Err
		return result
	}
	if file.Size > u.cfg.MaxFileBytes {
		result.Err = errs.TooLarge
		return result
	}
	if file.Size < 0 || file.Content == nil {
		result.Err = fmt.Errorf("%w: invalid file content", errs.InvalidInput)
		return result
	}
	if err := domain.ValidateOriginalName(result.Name); err != nil {
		result.Err = err
		return result
	}
	reader := bufio.NewReader(file.Content)
	header, err := reader.Peek(512)
	if err != nil && !errors.Is(err, io.EOF) {
		result.Err = fmt.Errorf("read file header: %w", err)
		return result
	}

	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	now := time.Now().UTC()
	expires := now.Add(reservationDuration)
	input := domain.FileMetaInput{
		OriginalName: result.Name,
		StoredName:   uuid.New(),
		Size:         file.Size,
		MIMEType:     http.DetectContentType(header),
		UploadedAt:   now,
		State:        domain.FileUploading,
		ExpiresAt:    &expires,
	}
	saved, err := u.reserve(ctx, input)
	if err != nil {
		result.Err = err
		return result
	}
	result.ID = saved.ID()
	result.State = domain.FileUploading

	content, err := u.storage.Stage(ctx, input.StoredName, reader, file.Size)
	if err != nil || content.Size != file.Size {
		if err == nil {
			err = fmt.Errorf("%w: file size differs from the multipart size", errs.InvalidInput)
		}
		result.Err = errors.Join(err, u.expedite(ctx, input.StoredName))
		return result
	}
	if err := ctx.Err(); err != nil {
		result.Err = errors.Join(err, u.expedite(ctx, input.StoredName))
		return result
	}
	if err := u.storage.Publish(input.StoredName); err != nil {
		result.Err = errors.Join(err, u.expedite(ctx, input.StoredName))
		return result
	}

	if err := u.complete(ctx, input.StoredName); err != nil {
		result.Err = errors.Join(err, u.expedite(ctx, input.StoredName))
		return result
	}
	result.State = domain.FileLoaded
	return result
}

func (u *usecase) reserve(ctx context.Context, in domain.FileMetaInput) (domain.FileMeta, error) {
	if err := in.Validate(); err != nil {
		return domain.FileMeta{}, err
	}
	var saved domain.FileMeta
	err := u.postgres.InTransaction(ctx, func(ctx context.Context) error {
		var err error
		saved, err = u.postgres.CreateFile(ctx, in)
		if err != nil {
			return err
		}
		return u.postgres.EnqueueFileJobs(ctx, []uuid.UUID{in.StoredName}, domain.FileRecoverUpload, *in.ExpiresAt)
	})
	if err != nil {
		return domain.FileMeta{}, fmt.Errorf("reserve upload: %w", err)
	}
	return saved, nil
}

func (u *usecase) complete(ctx context.Context, id uuid.UUID) error {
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
