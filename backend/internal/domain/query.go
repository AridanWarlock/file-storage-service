package domain

import (
	"fmt"
	"mime"
	"time"

	"filestorage/pkg/core"
	"filestorage/pkg/errs"
	"filestorage/pkg/validate"
)

type FileSort string

const (
	FileSortUploadDate FileSort = "uploadDate"
	FileSortName       FileSort = "fileName"
	FileSortSize       FileSort = "fileSize"
	FileSortMIMEType   FileSort = "mimeType"
)

type FileQuery struct {
	Sort   FileSort   `validate:"oneof=uploadDate fileName fileSize mimeType"`
	Order  core.Order `validate:"oneof=asc desc"`
	Filter FileQueryFilter
}

type FileQueryFilter struct {
	NameContains string `validate:"max=255"`
	MIMEType     string `validate:"omitempty,contains=/"`
	From         *time.Time
	To           *time.Time
}

func (q FileQuery) Validate() error {
	if err := validate.CheckStruct(q); err != nil {
		return err
	}
	f := q.Filter
	if f.From != nil && f.To != nil && !f.From.Before(*f.To) {
		return fmt.Errorf("%w: from must precede to", errs.InvalidInput)
	}
	if len(f.NameContains) > 255 {
		return fmt.Errorf("%w: name filter exceeds 255 bytes", errs.InvalidInput)
	}
	if f.MIMEType != "" {
		mediaType, _, err := mime.ParseMediaType(f.MIMEType)
		if err != nil || mediaType != f.MIMEType {
			return fmt.Errorf("%w: invalid MIME filter", errs.InvalidInput)
		}
	}
	return nil
}
