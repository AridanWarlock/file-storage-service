package list

import (
	"context"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/core"
)

type Input struct {
	AfterID *domain.FileID
	Limit   *core.PageLimit
}

func (in Input) Validate() error {
	if in.AfterID != nil {
		if err := in.AfterID.Validate(); err != nil {
			return err
		}
	}
	if in.Limit != nil {
		return in.Limit.Validate()
	}
	return nil
}

type Output struct {
	Files []domain.File
}

type Usecase interface {
	ListFiles(context.Context, Input) (Output, error)
}
