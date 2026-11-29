package recoverupload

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
	RecoverUpload(ctx context.Context, in Input) error
}
