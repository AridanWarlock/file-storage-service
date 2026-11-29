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

// Exclude path separators and controls throughout, and whitespace at either end.
var fileNamePattern = regexp.MustCompile(`^[^/\\\p{Cc}\p{Z}](?:[^/\\\p{Cc}]*[^/\\\p{Cc}\p{Z}])?$`)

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
}

type FileMetaInput struct {
	OriginalName string
	StoredName   uuid.UUID
	Size         int64
	MIMEType     string
	UploadedAt   time.Time
	State        FileState
}

func NewFileMeta(in FileMetaInput) (FileMeta, error) {
	file := FileMeta{
		originalName: in.OriginalName,
		storedName:   in.StoredName,
		size:         in.Size,
		mimeType:     in.MIMEType,
		uploadedAt:   in.UploadedAt.UTC(),
		state:        in.State,
	}
	if err := file.Validate(); err != nil {
		return FileMeta{}, err
	}
	return file, nil
}

func RestoreFileMeta(id int64, in FileMetaInput) (FileMeta, error) {
	if id <= 0 {
		return FileMeta{}, fmt.Errorf("%w: file id must be positive", errs.InvalidInput)
	}
	file, err := NewFileMeta(in)
	file.id = id
	return file, err
}

func (f FileMeta) Validate() error {
	fields := struct {
		Name       string    `validate:"required,ne=.,ne=.."`
		ID         uuid.UUID `validate:"required"`
		Size       int64     `validate:"gte=0"`
		MIME       string    `validate:"required"`
		UploadedAt time.Time `validate:"required"`
		State      FileState `validate:"oneof=uploading loaded to_delete"`
	}{
		Name: f.originalName, ID: f.storedName, Size: f.size,
		MIME: f.mimeType, UploadedAt: f.uploadedAt, State: f.state,
	}
	if err := validate.CheckStruct(fields); err != nil {
		return err
	}
	if err := validateOriginalName(f.originalName); err != nil {
		return err
	}
	mediaType, _, err := mime.ParseMediaType(f.mimeType)
	if err != nil || !strings.Contains(mediaType, "/") {
		return fmt.Errorf("%w: invalid MIME type", errs.InvalidInput)
	}
	return nil
}

func validateOriginalName(name string) error {
	if !utf8.ValidString(name) {
		return fmt.Errorf("%w: original file name must be valid UTF-8", errs.InvalidInput)
	}
	if len(name) > 255 {
		return fmt.Errorf("%w: original file name exceeds 255 bytes", errs.InvalidInput)
	}
	if !fileNamePattern.MatchString(name) {
		return fmt.Errorf("%w: invalid original file name", errs.InvalidInput)
	}
	return nil
}

func (f FileMeta) ID() int64             { return f.id }
func (f FileMeta) OriginalName() string  { return f.originalName }
func (f FileMeta) StoredName() uuid.UUID { return f.storedName }
func (f FileMeta) Size() int64           { return f.size }
func (f FileMeta) MIMEType() string      { return f.mimeType }
func (f FileMeta) UploadedAt() time.Time { return f.uploadedAt }
func (f FileMeta) State() FileState      { return f.state }
