package remove

import (
	"context"

	"filestorage/pkg/validate"
)

const MaxIDs = 100

type Input struct {
	IDs []int64
}

func (in Input) Validate() error {
	return validate.Check(validate.V.Var(in.IDs, "min=1,max=100,dive,gt=0"))
}

type Usecase interface {
	DeleteFiles(ctx context.Context, in Input) error
}
