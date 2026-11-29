package filestorage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/google/uuid"

	"filestorage/pkg/errs"
	"filestorage/pkg/validate"
)

type Config struct {
	Directory string `env:"UPLOADS_DIR" envDefault:"uploads" validate:"required"`
}

func (c Config) Validate() error { return validate.CheckStruct(c) }

type Storage struct {
	root *os.Root
}

func New(cfg Config) (*Storage, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(cfg.Directory, 0o750); err != nil {
		return nil, fmt.Errorf("create storage directory: %w", err)
	}
	root, err := os.OpenRoot(cfg.Directory)
	if err != nil {
		return nil, fmt.Errorf("open storage directory: %w", err)
	}
	return &Storage{root: root}, nil
}

func (s *Storage) Close() error { return s.root.Close() }

func (s *Storage) Write(ctx context.Context, id uuid.UUID, input io.Reader, expectedSize int64) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	file, err := s.root.OpenFile(id.String(), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create stored file: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	input = contextReader{ctx: ctx, reader: input}
	// Keep one excess byte so recovery rejects an oversized file as well.
	reader := io.MultiReader(io.LimitReader(input, expectedSize), io.LimitReader(input, 1))
	size, err := io.Copy(file, reader)
	if err != nil {
		return fmt.Errorf("write stored file: %w", err)
	}
	if size != expectedSize {
		return fmt.Errorf("%w: file size differs from the multipart size", errs.InvalidInput)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("sync stored file: %w", err)
	}
	return s.syncDirectory()
}

func (s *Storage) Open(id uuid.UUID) (io.ReadSeekCloser, error) {
	file, err := s.root.Open(id.String())
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %w", errs.NotFound, err)
	}
	if err != nil {
		return nil, fmt.Errorf("open stored file: %w", err)
	}
	return file, nil
}

func (s *Storage) Verify(id uuid.UUID, expectedSize int64) (matches bool, err error) {
	file, err := s.root.Open(id.String())
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("open file for recovery: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	info, err := file.Stat()
	if err != nil {
		return false, fmt.Errorf("stat stored file: %w", err)
	}
	if !info.Mode().IsRegular() || info.Size() != expectedSize {
		return false, nil
	}
	if err := file.Sync(); err != nil {
		return false, fmt.Errorf("sync recovered file: %w", err)
	}
	if err := s.syncDirectory(); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Storage) Remove(id uuid.UUID) error {
	if err := s.root.Remove(id.String()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove stored file: %w", err)
	}
	return s.syncDirectory()
}

func (s *Storage) syncDirectory() error {
	dir, err := s.root.Open(".")
	if err != nil {
		return fmt.Errorf("open storage directory for sync: %w", err)
	}
	if err := errors.Join(dir.Sync(), dir.Close()); err != nil {
		return fmt.Errorf("sync storage directory: %w", err)
	}
	return nil
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}
