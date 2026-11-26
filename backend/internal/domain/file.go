package domain

import (
	"errors"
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

var fileNamePattern = regexp.MustCompile(`^[^/\\\p{Cc}]+$`)

type FileID int64

func (id FileID) Validate() error {
	return validate.Check(validate.V.Var(id, "gt=0"))
}

type AttributesInput struct {
	OriginalName string
	StoredName   uuid.UUID
	Size         int64
	MIMEType     string
	UploadedAt   time.Time
}

type Attributes struct {
	originalName string
	storedName   uuid.UUID
	size         int64
	mimeType     string
	uploadedAt   time.Time
}

type File struct {
	id         FileID
	attributes Attributes
}

func NewAttributes(input AttributesInput) (Attributes, error) {
	input.OriginalName = strings.TrimSpace(input.OriginalName)
	return restoreAttributes(input)
}

func ValidateOriginalName(name string) error {
	if !utf8.ValidString(name) || len(name) > 255 ||
		strings.TrimSpace(name) != name || !fileNamePattern.MatchString(name) {
		return fmt.Errorf("%w: invalid original file name", errs.InvalidInput)
	}
	return validate.Check(validate.V.Var(name, "required,ne=.,ne=.."))
}

func (a Attributes) Validate() error {
	mediaType, _, err := mime.ParseMediaType(a.mimeType)
	if err != nil || !strings.Contains(mediaType, "/") {
		return fmt.Errorf("%w: invalid MIME type", errs.InvalidInput)
	}
	if a.storedName == uuid.Nil {
		return fmt.Errorf("%w: stored file UUID is required", errs.InvalidInput)
	}
	return errors.Join(
		ValidateOriginalName(a.originalName),
		validate.Check(validate.V.Var(a.size, "gte=0")),
		validate.Check(validate.V.Var(a.uploadedAt, "required")),
	)
}

func (a Attributes) OriginalName() string  { return a.originalName }
func (a Attributes) StoredName() uuid.UUID { return a.storedName }
func (a Attributes) Size() int64           { return a.size }
func (a Attributes) MIMEType() string      { return a.mimeType }
func (a Attributes) UploadedAt() time.Time { return a.uploadedAt }

func NewFile(id FileID, input AttributesInput) (File, error) {
	input.OriginalName = strings.TrimSpace(input.OriginalName)
	return RestoreFile(id, input)
}

func RestoreFile(id FileID, input AttributesInput) (File, error) {
	if err := id.Validate(); err != nil {
		return File{}, err
	}
	attributes, err := restoreAttributes(input)
	if err != nil {
		return File{}, err
	}
	return File{id: id, attributes: attributes}, nil
}

func (f File) Validate() error { return errors.Join(f.id.Validate(), f.attributes.Validate()) }

func (f File) ID() FileID             { return f.id }
func (f File) Attributes() Attributes { return f.attributes }

func restoreAttributes(input AttributesInput) (Attributes, error) {
	a := Attributes{
		originalName: input.OriginalName,
		storedName:   input.StoredName,
		size:         input.Size,
		mimeType:     input.MIMEType,
		uploadedAt:   input.UploadedAt.UTC(),
	}
	if err := a.Validate(); err != nil {
		return Attributes{}, err
	}
	return a, nil
}
