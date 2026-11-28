package filestorage

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/google/uuid"

	"filestorage/pkg/errs"
)

type Config struct {
	Directory string `env:"UPLOADS_DIR,notEmpty" envDefault:"uploads"`
}

type Storage struct {
	root *os.Root
}

type Content struct {
	Size     int64
	MIMEType string
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func New(cfg Config) (*Storage, error) {
	if err := os.MkdirAll(cfg.Directory, 0o750); err != nil {
		return nil, fmt.Errorf("create storage directory: %w", err)
	}
	root, err := os.OpenRoot(cfg.Directory)
	if err != nil {
		return nil, fmt.Errorf("open storage directory: %w", err)
	}
	return &Storage{root: root}, nil
}

func (v *Storage) Close() error {
	return v.root.Close()
}

func (v *Storage) Stage(ctx context.Context, id uuid.UUID, input io.Reader, limit int64) (_ Content, err error) {
	reader := bufio.NewReader(io.LimitReader(contextReader{ctx: ctx, reader: input}, limit+1))
	header, err := reader.Peek(512)
	if err != nil && !errors.Is(err, io.EOF) {
		return Content{}, fmt.Errorf("read file header: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return Content{}, err
	}
	file, err := v.root.OpenFile(stagedName(id), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return Content{}, fmt.Errorf("create staged file: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	size, err := io.Copy(file, reader)
	if err != nil {
		return Content{}, fmt.Errorf("write staged file: %w", err)
	}
	if size > limit {
		return Content{}, errs.TooLarge
	}
	if err := file.Sync(); err != nil {
		return Content{}, fmt.Errorf("sync staged file: %w", err)
	}
	return Content{Size: size, MIMEType: http.DetectContentType(header)}, nil
}

func (v *Storage) Publish(id uuid.UUID) error {
	err := v.root.Rename(stagedName(id), id.String())
	if errors.Is(err, os.ErrNotExist) {
		// A previous attempt can have moved the file before acknowledging the job.
		if _, statErr := v.root.Stat(id.String()); statErr == nil {
			return nil
		}
	}
	if err != nil {
		return fmt.Errorf("publish staged file: %w", err)
	}
	return nil
}

func (v *Storage) Open(id uuid.UUID) (io.ReadSeekCloser, error) {
	file, err := v.root.Open(id.String())
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %w", errs.NotFound, err)
	}
	if err != nil {
		return nil, fmt.Errorf("open stored file: %w", err)
	}
	return file, nil
}

func (v *Storage) Remove(id uuid.UUID) error {
	// Removing staging first makes this safe against a concurrent atomic Publish.
	for _, name := range []string{stagedName(id), id.String()} {
		if err := v.root.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove file from volume: %w", err)
		}
	}
	return nil
}

func stagedName(id uuid.UUID) string {
	return ".staged-" + id.String()
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}

func (v *Storage) Recover(id uuid.UUID, expectedSize int64) (bool, error) {
	info, err := v.root.Stat(id.String())
	if err == nil {
		return info.Mode().IsRegular() && info.Size() == expectedSize, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return false, fmt.Errorf("stat stored file: %w", err)
	}

	file, err := v.root.Open(stagedName(id))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("open staged file for recovery: %w", err)
	}
	info, statErr := file.Stat()
	var syncErr error
	matches := statErr == nil && info.Mode().IsRegular() && info.Size() == expectedSize
	if matches {
		syncErr = file.Sync()
	}
	if err := errors.Join(statErr, syncErr, file.Close()); err != nil {
		return false, fmt.Errorf("verify staged file for recovery: %w", err)
	}
	if !matches {
		return false, nil
	}
	if err := v.Publish(id); err != nil {
		return false, err
	}
	return true, nil
}

func (c Config) Validate() error {
	if c.Directory == "" {
		return fmt.Errorf("%w: UPLOADS_DIR is required", errs.InvalidInput)
	}
	return nil
}
