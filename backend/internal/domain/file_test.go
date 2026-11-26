package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"file-storage-service/pkg/errs"
)

func TestRestoreFileValidatesPersistedMetadata(t *testing.T) {
	t.Parallel()

	at := time.Date(2026, 5, 1, 12, 0, 0, 0, time.FixedZone("UTC+3", 3*3600))
	valid := AttributesInput{
		OriginalName: "отчёт.pdf",
		StoredName:   uuid.New(),
		Size:         0,
		MIMEType:     "application/pdf",
		UploadedAt:   at,
	}
	file, err := RestoreFile(1, valid)
	if err != nil {
		t.Fatalf("restore a valid file: %v", err)
	}
	attrs := file.Attributes()
	if !attrs.UploadedAt().Equal(at) || attrs.UploadedAt().Location() != time.UTC || attrs.Size() != 0 {
		t.Fatalf("restore metadata: unexpected time %v or size %d", attrs.UploadedAt(), attrs.Size())
	}

	for _, tc := range []struct {
		name string
		edit func(*AttributesInput)
	}{
		{name: "empty name", edit: func(in *AttributesInput) { in.OriginalName = " " }},
		{name: "path separator", edit: func(in *AttributesInput) { in.OriginalName = "dir/name" }},
		{name: "negative size", edit: func(in *AttributesInput) { in.Size = -1 }},
		{name: "missing storage UUID", edit: func(in *AttributesInput) { in.StoredName = uuid.Nil }},
		{name: "invalid MIME type", edit: func(in *AttributesInput) { in.MIMEType = "unknown" }},
		{name: "missing upload date", edit: func(in *AttributesInput) { in.UploadedAt = time.Time{} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			input := valid
			tc.edit(&input)
			if _, err := RestoreFile(1, input); !errors.Is(err, errs.InvalidInput) {
				t.Fatalf("restore invalid metadata: got %v, want %v", err, errs.InvalidInput)
			}
		})
	}

	if _, err := RestoreFile(0, valid); !errors.Is(err, errs.InvalidInput) {
		t.Fatalf("restore with zero ID: got %v, want %v", err, errs.InvalidInput)
	}
}
