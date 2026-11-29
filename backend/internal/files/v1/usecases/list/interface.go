package list

import (
	"context"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
)

const defaultLimit core.PageLimit = 50

type Input struct {
	Query  domain.FileQuery
	Limit  *core.PageLimit
	Offset core.PageOffset
}

type Output struct {
	Files []domain.FileMeta
	Total int64
}

type Usecase interface {
	ListAllFiles(ctx context.Context) ([]domain.FileMeta, error)
	ListFiles(ctx context.Context, in Input) (Output, error)
}
