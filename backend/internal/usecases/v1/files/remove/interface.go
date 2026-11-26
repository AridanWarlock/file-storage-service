package remove

import (
	"context"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/validate"
)

const MaxIDs = 100

type Input struct {
	IDs []domain.FileID
}

func (in Input) Validate() error {
	if err := validate.V(len(in.IDs) > 0 && len(in.IDs) <= MaxIDs, "provide between 1 and 100 file IDs"); err != nil {
		return err
	}
	for _, id := range in.IDs {
		if err := id.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type Failure struct {
	ID    domain.FileID
	Cause error
}

type Output struct {
	DeletedIDs []domain.FileID
	Failures   []Failure
}

type Usecase interface {
	DeleteFiles(context.Context, Input) (Output, error)
}
