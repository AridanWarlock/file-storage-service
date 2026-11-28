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
		limitErr = core.ValidatePageLimit(*in.Limit)
	}
	return validate.Check(in.Query.Validate(), limitErr)
}

type Output struct {
	Files []domain.FileMeta
	Next  *domain.FileCursor
}

type Usecase interface {
	ListFiles(ctx context.Context, in Input) (Output, error)
}
