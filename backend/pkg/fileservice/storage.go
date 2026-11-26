package fileservice

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"file-storage-service/pkg/errs"
)

type Storage struct {
	root *os.Root
}

func New(directory string) (*Storage, error) {
	if err := os.MkdirAll(directory, 0o750); err != nil {
		return nil, fmt.Errorf("create upload directory: %w", err)
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, fmt.Errorf("open upload directory: %w", err)
	}
	return &Storage{root: root}, nil
}

func (s *Storage) Close() error {
	return s.root.Close()
}

type Content struct {
	Size     int64
	MIMEType string
}

func (s *Storage) Write(ctx context.Context, name string, input io.Reader, limit int64) (Content, error) {
	reader := bufio.NewReader(io.LimitReader(contextReader{ctx: ctx, reader: input}, limit+1))
	header, err := reader.Peek(512)
	if err != nil && !errors.Is(err, io.EOF) {
		return Content{}, fmt.Errorf("read file header: %w", err)
	}
	mediaType := http.DetectContentType(header)

	file, err := s.root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return Content{}, fmt.Errorf("create stored file: %w", err)
	}
	size, err := writeFile(file, reader, limit)
	if err != nil {
		if cleanupErr := s.Remove(name); cleanupErr != nil && !errors.Is(cleanupErr, errs.NotFound) {
			err = errors.Join(err, fmt.Errorf("%w: remove partial content: %w", errs.CleanupFailed, cleanupErr))
		}
		return Content{}, err
	}
	return Content{Size: size, MIMEType: mediaType}, nil
}

func writeFile(file *os.File, content io.Reader, limit int64) (size int64, err error) {
	defer func() { err = errors.Join(err, file.Close()) }()
	size, err = io.Copy(file, content)
	if err != nil {
		return 0, fmt.Errorf("write file content: %w", err)
	}
	if size > limit {
		return 0, errs.TooLarge
	}
	if err := file.Sync(); err != nil {
		return 0, fmt.Errorf("sync file content: %w", err)
	}
	return size, nil
}

func (s *Storage) Open(name string) (io.ReadSeekCloser, error) {
	file, err := s.root.Open(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %w", errs.NotFound, err)
	}
	if err != nil {
		return nil, fmt.Errorf("open stored file: %w", err)
	}
	return file, nil
}

func (s *Storage) Remove(name string) error {
	err := s.root.Remove(name)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: %w", errs.NotFound, err)
	}
	if err != nil {
		return fmt.Errorf("remove stored file: %w", err)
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
