package recoverupload

import (
	"context"

	"github.com/google/uuid"
)

type Input struct {
	StorageID  uuid.UUID
	LeaseToken uuid.UUID
}

type Usecase interface {
	RecoverUpload(ctx context.Context, in Input) error
}
