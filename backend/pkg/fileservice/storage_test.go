package fileservice

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"testing/iotest"

	"file-storage-service/pkg/errs"
)

func TestWritePreservesExistingContent(t *testing.T) {
	t.Parallel()
	storage := openTestStorage(t)

	content, err := storage.Write(t.Context(), "object", strings.NewReader("content"), 7)
	if err != nil {
		t.Fatalf("write at size limit: %v", err)
	}
	if content.Size != 7 || content.MIMEType != "text/plain; charset=utf-8" {
		t.Fatalf("read stored file properties: got %+v", content)
	}
	_, err = storage.Write(t.Context(), "object", strings.NewReader("other"), 7)
	if !errors.Is(err, os.ErrExist) {
		t.Fatalf("write with same stored name: got %v, want %v", err, os.ErrExist)
	}
	file, err := storage.Open("object")
	if err != nil {
		t.Fatalf("open stored content: %v", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			t.Errorf("close stored content: %v", err)
		}
	}()
	data, err := io.ReadAll(file)
	if err != nil || string(data) != "content" {
		t.Fatalf("read after rejected write: got %q, %v", data, err)
	}
}

func TestWriteRemovesIncompleteContent(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		reader io.Reader
		want   error
	}{
		{name: "over limit", reader: strings.NewReader(strings.Repeat("a", 1025)), want: errs.TooLarge},
		{
			name:   "stream failure",
			reader: io.MultiReader(strings.NewReader(strings.Repeat("a", 512)), iotest.ErrReader(io.ErrUnexpectedEOF)),
			want:   io.ErrUnexpectedEOF,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			storage := openTestStorage(t)

			_, err := storage.Write(t.Context(), "incomplete", tc.reader, 1024)
			if !errors.Is(err, tc.want) {
				t.Fatalf("write incomplete stream: got %v, want %v", err, tc.want)
			}
			file, err := storage.Open("incomplete")
			if err == nil {
				_ = file.Close()
				t.Fatal("incomplete file was left on disk")
			}
			if !errors.Is(err, errs.NotFound) {
				t.Fatalf("check incomplete file: got %v, want %v", err, errs.NotFound)
			}
		})
	}
}

func openTestStorage(t *testing.T) *Storage {
	t.Helper()
	storage, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("open test storage: %v", err)
	}
	t.Cleanup(func() {
		if err := storage.Close(); err != nil {
			t.Errorf("close test storage: %v", err)
		}
	})
	return storage
}
