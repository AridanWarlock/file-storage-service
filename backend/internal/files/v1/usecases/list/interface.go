package list

import (
	"context"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
	"filestorage/pkg/validate"
)

const defaultLimit core.PageLimit = 50

type Input struct {
	Query domain.FileQuery
	Limit *core.PageLimit
}

func (in Input) Validate() error {
	var limitErr error
	if in.Limit != nil {
		limitErr = in.Limit.Validate()
	}
	return validate.Check(in.Query.Validate(), limitErr)
}

type Output struct {
	Files []domain.FileMeta
	Total int64
}

type Usecase interface {
	ListFiles(ctx context.Context, in Input) (Output, error)
}
