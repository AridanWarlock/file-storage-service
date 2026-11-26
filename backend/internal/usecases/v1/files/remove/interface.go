package remove

import (
	"context"

	"filestorage/internal/domain"
	"filestorage/pkg/validate"
)

const MaxIDs = 100

type Input struct {
	IDs []domain.FileID
}

func (in Input) Validate() error {
	return validate.Check(validate.V.Var(in.IDs, "min=1,max=100,dive,gt=0"))
}

type Usecase interface {
	DeleteFiles(ctx context.Context, in Input) error
}
