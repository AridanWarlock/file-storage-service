package domain

import (
	"fmt"
	"mime"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"filestorage/pkg/errs"
	"filestorage/pkg/validate"
)

// A file name cannot contain path separators or Unicode control characters.
var fileNamePattern = regexp.MustCompile(`^[^/\\\p{Cc}]+$`)

type FileState string

const (
	FileUploading FileState = "uploading"
	FileLoaded    FileState = "loaded"
	FileToDelete  FileState = "to_delete"
)

type FileMeta struct {
	id           int64
	originalName string
	storedName   uuid.UUID
	size         int64
	mimeType     string
	uploadedAt   time.Time
	state        FileState
	expiresAt    *time.Time
}

type FileMetaInput struct {
	OriginalName string    `validate:"required,ne=.,ne=.."`
	StoredName   uuid.UUID `validate:"required"`
	Size         int64     `validate:"gte=0"`
	MIMEType     string    `validate:"required"`
	UploadedAt   time.Time `validate:"required"`
	State        FileState `validate:"oneof=uploading loaded to_delete"`
	ExpiresAt    *time.Time
}

func ValidateOriginalName(name string) error {
	if !utf8.ValidString(name) || len(name) > 255 ||
		strings.TrimSpace(name) != name || !fileNamePattern.MatchString(name) {
		return fmt.Errorf("%w: invalid original file name", errs.InvalidInput)
	}
	return validate.Check(validate.V.Var(name, "required,ne=.,ne=.."))
}

func (in FileMetaInput) Validate() error {
	mediaType, _, err := mime.ParseMediaType(in.MIMEType)
	if err != nil || !strings.Contains(mediaType, "/") {
		return fmt.Errorf("%w: invalid MIME type", errs.InvalidInput)
	}
	if in.StoredName == uuid.Nil {
		return fmt.Errorf("%w: stored file UUID is required", errs.InvalidInput)
	}
	if (in.State == FileUploading) != (in.ExpiresAt != nil) ||
		(in.ExpiresAt != nil && in.ExpiresAt.Before(in.UploadedAt)) {
		return fmt.Errorf("%w: invalid expiration for file state %s", errs.InvalidInput, in.State)
	}
	return validate.Check(validate.V.Struct(in), ValidateOriginalName(in.OriginalName))
}

func RestoreFileMeta(id int64, in FileMetaInput) (FileMeta, error) {
	if err := validate.Check(validate.V.Var(id, "gt=0"), in.Validate()); err != nil {
		return FileMeta{}, err
	}
	var expiry *time.Time
	if in.ExpiresAt != nil {
		t := in.ExpiresAt.UTC()
		expiry = &t
	}
	return FileMeta{
		id:           id,
		originalName: in.OriginalName,
		storedName:   in.StoredName,
		size:         in.Size,
		mimeType:     in.MIMEType,
		uploadedAt:   in.UploadedAt.UTC(),
		state:        in.State,
		expiresAt:    expiry,
	}, nil
}

func (f FileMeta) ID() int64             { return f.id }
func (f FileMeta) OriginalName() string  { return f.originalName }
func (f FileMeta) StoredName() uuid.UUID { return f.storedName }
func (f FileMeta) Size() int64           { return f.size }
func (f FileMeta) MIMEType() string      { return f.mimeType }
func (f FileMeta) UploadedAt() time.Time { return f.uploadedAt }
func (f FileMeta) State() FileState      { return f.state }

func (f FileMeta) ExpiresAt() *time.Time {
	if f.expiresAt == nil {
		return nil
	}
	value := *f.expiresAt
	return &value
}
