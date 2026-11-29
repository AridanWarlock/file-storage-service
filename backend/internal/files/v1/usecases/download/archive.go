package download

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"math"

	"filestorage/internal/domain"
)

const archiveBatchSize = 100

type ArchiveRepository interface {
	ListArchiveFileMeta(ctx context.Context, maxID, limit int64) ([]domain.FileMeta, error)
}

type Archive struct {
	repository ArchiveRepository
	storage    Storage
}

func NewArchive(repository ArchiveRepository, storage Storage) *Archive {
	return &Archive{repository: repository, storage: storage}
}

func (a *Archive) Stream(ctx context.Context, start func() io.Writer) error {
	files, err := a.repository.ListArchiveFileMeta(ctx, math.MaxInt64, archiveBatchSize)
	if err != nil {
		return err
	}

	archive := zip.NewWriter(start())
	for len(files) > 0 {
		for _, file := range files {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := a.writeFile(archive, file); err != nil {
				return fmt.Errorf("archive file %d: %w", file.ID(), err)
			}
		}
		if len(files) < archiveBatchSize {
			break
		}
		files, err = a.repository.ListArchiveFileMeta(ctx, files[len(files)-1].ID()-1, archiveBatchSize)
		if err != nil {
			return err
		}
	}
	if err := archive.Close(); err != nil {
		return fmt.Errorf("finish ZIP: %w", err)
	}
	return nil
}

func (a *Archive) writeFile(archive *zip.Writer, file domain.FileMeta) (err error) {
	content, err := a.storage.Open(file.StoredName())
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer func() { err = errors.Join(err, content.Close()) }()

	entry, err := archive.CreateHeader(&zip.FileHeader{
		Name:     fmt.Sprintf("%d/%s", file.ID(), file.OriginalName()),
		Method:   zip.Store,
		Modified: file.UploadedAt(),
	})
	if err != nil {
		return fmt.Errorf("create ZIP entry: %w", err)
	}
	written, err := io.Copy(entry, content)
	if err != nil {
		return fmt.Errorf("copy file: %w", err)
	}
	if written != file.Size() {
		return fmt.Errorf("read %d bytes, expected %d", written, file.Size())
	}
	return nil
}
