package removecontent

import (
	"context"

	"github.com/google/uuid"
)

type Input struct {
	StorageID  uuid.UUID
	LeaseToken uuid.UUID
}

type Usecase interface {
	RemoveContent(ctx context.Context, in Input) error
}
