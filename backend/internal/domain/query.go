package domain

import (
	"fmt"
	"mime"
	"strings"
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
)

type FileQuery struct {
	Sort   FileSort
	Order  core.Order
	Filter FileQueryFilter
	After  *FileCursor
}

type FileQueryFilter struct {
	NameContains string
	MIMEType     string
	From         *time.Time
	To           *time.Time
}

type FileCursor struct {
	ID         int64      `json:"id"`
	Sort       FileSort   `json:"sort"`
	Order      core.Order `json:"order"`
	Name       string     `json:"name,omitempty"`
	Size       int64      `json:"size,omitempty"`
	UploadedAt time.Time  `json:"uploadedAt,omitzero"`
}

func (q FileQuery) Validate() error {
	if err := validate.Check(
		validate.V.Var(q.Sort, "oneof=uploadDate fileName fileSize"),
		validate.V.Var(q.Order, "oneof=asc desc"),
	); err != nil {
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
		if err != nil || mediaType != f.MIMEType || !strings.Contains(mediaType, "/") {
			return fmt.Errorf("%w: invalid MIME filter", errs.InvalidInput)
		}
	}
	if a := q.After; a != nil {
		if a.ID <= 0 || a.Sort != q.Sort || a.Order != q.Order {
			return fmt.Errorf("%w: cursor does not match the sort order", errs.InvalidInput)
		}
		switch q.Sort {
		case FileSortName:
			return ValidateOriginalName(a.Name)
		case FileSortSize:
			return validate.Check(validate.V.Var(a.Size, "gte=0"))
		case FileSortUploadDate:
			return validate.Check(validate.V.Var(a.UploadedAt, "required"))
		}
	}
	return nil
}

func (q FileQuery) Cursor(f FileMeta) FileCursor {
	cursor := FileCursor{ID: f.ID(), Sort: q.Sort, Order: q.Order}
	switch q.Sort {
	case FileSortName:
		cursor.Name = f.OriginalName()
	case FileSortSize:
		cursor.Size = f.Size()
	case FileSortUploadDate:
		cursor.UploadedAt = f.UploadedAt()
	}
	return cursor
}
