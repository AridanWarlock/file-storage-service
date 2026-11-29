package removecontent

import (
	"context"

	"github.com/google/uuid"

	"filestorage/pkg/validate"
)

type Input struct {
	StorageID  uuid.UUID `validate:"required"`
	LeaseToken uuid.UUID `validate:"required"`
}

func (in Input) Validate() error { return validate.CheckStruct(in) }

type Usecase interface {
	RemovePendingContent(ctx context.Context, id uuid.UUID) error
	RemoveContent(ctx context.Context, in Input) error
}
