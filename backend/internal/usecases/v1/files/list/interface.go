package list

import (
	"context"
	"fmt"
	"mime"
	"strings"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
	"filestorage/pkg/errs"
	"filestorage/pkg/validate"
)

const defaultLimit core.PageLimit = 50

type Input struct {
	Filter domain.FileQuery
	Limit  *core.PageLimit
}

func (in Input) Validate() error {
	f := in.Filter
	if f.Sort != "" {
		if err := validate.Check(validate.V.Var(f.Sort, "oneof=uploadDate fileName fileSize")); err != nil {
			return err
		}
	}
	if f.AfterID != nil {
		if err := f.AfterID.Validate(); err != nil {
			return err
		}
	}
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
	if in.Limit != nil {
		return in.Limit.Validate()
	}
	return nil
}

type Output struct {
	Files []domain.File
}

type Usecase interface {
	ListFiles(ctx context.Context, in Input) (Output, error)
}
