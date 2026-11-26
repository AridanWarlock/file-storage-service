package upload

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
	"filestorage/pkg/filestorage"
)

type Postgres interface {
	ReserveUploads(ctx context.Context, ids []uuid.UUID) error
	ActivateUploads(ctx context.Context, files []domain.Attributes) ([]domain.File, error)
	ExpireUploads(ctx context.Context, ids []uuid.UUID) error
}

type Volume interface {
	Stage(ctx context.Context, id uuid.UUID, input io.Reader, limit int64) (filestorage.Content, error)
}

type usecase struct {
	postgres Postgres
	volume   Volume
}

func New(postgres Postgres, volume Volume) Usecase {
	return &usecase{postgres: postgres, volume: volume}
}

func (u *usecase) UploadFiles(ctx context.Context, in Input) (_ Output, err error) {
	if err := in.Validate(); err != nil {
		return Output{}, err
	}
	names := make([]string, len(in.Files))
	ids := make([]uuid.UUID, len(in.Files))
	for i, file := range in.Files {
		if file.Content == nil {
			return Output{}, fmt.Errorf("%w: missing file content", errs.InvalidInput)
		}
		names[i] = strings.TrimSpace(file.Name)
		if err := domain.ValidateOriginalName(names[i]); err != nil {
			return Output{}, err
		}
		ids[i] = uuid.New()
	}

	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if err := u.postgres.ReserveUploads(ctx, ids); err != nil {
		return Output{}, fmt.Errorf("reserve upload batch: %w", err)
	}
	defer func() {
		if err == nil {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		// An ambiguous activation can only expire reservations still in staging.
		err = errors.Join(err, u.postgres.ExpireUploads(cleanupCtx, ids))
	}()

	files := make([]domain.Attributes, len(in.Files))
	group, stageCtx := errgroup.WithContext(ctx)
	group.SetLimit(4)
	for i, input := range in.Files {
		group.Go(func() error {
			content, err := u.volume.Stage(stageCtx, ids[i], input.Content, MaxFileBytes)
			if err != nil {
				return fmt.Errorf("stage file %d: %w", i+1, err)
			}
			files[i], err = domain.NewAttributes(domain.AttributesInput{
				OriginalName: names[i],
				StoredName:   ids[i],
				Size:         content.Size,
				MIMEType:     content.MIMEType,
				UploadedAt:   time.Now(),
			})
			return err
		})
	}
	if err := group.Wait(); err != nil {
		return Output{}, err
	}
	accepted, err := u.postgres.ActivateUploads(ctx, files)
	if err != nil {
		return Output{}, fmt.Errorf("accept upload batch: %w", err)
	}
	return Output{Files: accepted}, nil
}
