package domain

import (
	"errors"
	"mime"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"file-storage-service/pkg/validate"
)

type FileID int64

func (id FileID) Validate() error {
	return validate.V(id > 0, "file ID must be positive")
}

type AttributesInput struct {
	OriginalName string
	StoredName   uuid.UUID
	Size         int64
	MIMEType     string
	UploadedAt   time.Time
}

type Attributes struct {
	data AttributesInput
}

func NewAttributes(input AttributesInput) (Attributes, error) {
	input.UploadedAt = input.UploadedAt.UTC()
	attributes := Attributes{data: input}
	if err := attributes.Validate(); err != nil {
		return Attributes{}, err
	}
	return attributes, nil
}

func ValidateOriginalName(name string) error {
	return validate.V(
		utf8.ValidString(name) &&
			len(name) <= 255 &&
			strings.TrimSpace(name) != "" &&
			name != "." && name != ".." &&
			!strings.ContainsAny(name, `/\`) &&
			strings.IndexFunc(name, unicode.IsControl) < 0,
		"invalid original file name",
	)
}

func (a Attributes) Validate() error {
	mediaType, _, err := mime.ParseMediaType(a.data.MIMEType)
	return errors.Join(
		ValidateOriginalName(a.data.OriginalName),
		validate.V(a.data.StoredName != uuid.Nil, "stored file UUID is required"),
		validate.V(a.data.Size >= 0, "file size cannot be negative"),
		validate.V(err == nil && strings.Contains(mediaType, "/"), "invalid MIME type"),
		validate.V(!a.data.UploadedAt.IsZero(), "upload date is required"),
	)
}

func (a Attributes) OriginalName() string  { return a.data.OriginalName }
func (a Attributes) StoredName() uuid.UUID { return a.data.StoredName }
func (a Attributes) Size() int64           { return a.data.Size }
func (a Attributes) MIMEType() string      { return a.data.MIMEType }
func (a Attributes) UploadedAt() time.Time { return a.data.UploadedAt }

type File struct {
	id         FileID
	attributes Attributes
}

func NewFile(id FileID, attributes AttributesInput) (File, error) {
	file := File{id: id, attributes: Attributes{data: attributes}}
	file.attributes.data.UploadedAt = attributes.UploadedAt.UTC()
	if err := file.Validate(); err != nil {
		return File{}, err
	}
	return file, nil
}

func RestoreFile(id FileID, attributes AttributesInput) (File, error) {
	return NewFile(id, attributes)
}

func (f File) Validate() error { return errors.Join(f.id.Validate(), f.attributes.Validate()) }

func (f File) ID() FileID             { return f.id }
func (f File) Attributes() Attributes { return f.attributes }
