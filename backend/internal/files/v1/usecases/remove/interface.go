package remove

import (
	"context"

	"filestorage/pkg/validate"
)

type Input struct {
	IDs []int64 `validate:"min=1,max=100,dive,gt=0"`
}

func (in Input) Validate() error { return validate.CheckStruct(in) }

type Usecase interface {
	DeleteFiles(ctx context.Context, in Input) ([]int64, error)
}
