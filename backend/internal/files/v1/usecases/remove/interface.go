package remove

import (
	"context"

	"filestorage/pkg/validate"
)

const MaxIDs = 100

type Input struct {
	IDs []int64 `validate:"min=1,max=100,dive,gt=0"`
}

func (in Input) Validate() error { return validate.CheckStruct(in) }

type Result struct {
	ID  int64
	Err error
}

type Usecase interface {
	ScheduleDeletion(ctx context.Context, in Input) error
	DeleteFiles(ctx context.Context, in Input) ([]Result, error)
}
