package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"filestorage/pkg/errs"
)

func TestRestoreFileValidatesPersistedMetadata(t *testing.T) {
	t.Parallel()

	at := time.Date(2026, 5, 1, 12, 0, 0, 0, time.FixedZone("UTC+3", 3*3600))
	valid := FileMetaInput{
		OriginalName: "отчёт.pdf",
		StoredName:   uuid.New(),
		Size:         0,
		MIMEType:     "application/pdf",
		UploadedAt:   at,
		State:        FileLoaded,
	}
	file, err := RestoreFileMeta(1, valid)
	if err != nil {
		t.Fatalf("restore a valid file: %v", err)
	}
	attrs := file
	if !attrs.UploadedAt().Equal(at) || attrs.UploadedAt().Location() != time.UTC || attrs.Size() != 0 {
		t.Fatalf("restore metadata: unexpected time %v or size %d", attrs.UploadedAt(), attrs.Size())
	}

	for _, tc := range []struct {
		name string
		edit func(*FileMetaInput)
	}{
		{name: "empty name", edit: func(in *FileMetaInput) { in.OriginalName = " " }},
		{name: "path separator", edit: func(in *FileMetaInput) { in.OriginalName = "dir/name" }},
		{name: "invalid state", edit: func(in *FileMetaInput) { in.State = "unknown" }},
		{name: "unicode space at the end", edit: func(in *FileMetaInput) { in.OriginalName = "name\u00a0" }},
		{name: "negative size", edit: func(in *FileMetaInput) { in.Size = -1 }},
		{name: "missing storage UUID", edit: func(in *FileMetaInput) { in.StoredName = uuid.Nil }},
		{name: "invalid MIME type", edit: func(in *FileMetaInput) { in.MIMEType = "unknown" }},
		{name: "missing upload date", edit: func(in *FileMetaInput) { in.UploadedAt = time.Time{} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			input := valid
			tc.edit(&input)
			if _, err := RestoreFileMeta(1, input); !errors.Is(err, errs.InvalidInput) {
				t.Fatalf("restore invalid metadata: got %v, want %v", err, errs.InvalidInput)
			}
		})
	}

	if _, err := RestoreFileMeta(0, valid); !errors.Is(err, errs.InvalidInput) {
		t.Fatalf("restore with zero ID: got %v, want %v", err, errs.InvalidInput)
	}
}
