package core

import (
	"fmt"

	"filestorage/pkg/errs"
)

type PageLimit = uint64

const MaxPageLimit PageLimit = 1000

type Order string

const (
	Asc  Order = "asc"
	Desc Order = "desc"
)

func ValidatePageLimit(limit PageLimit) error {
	if limit == 0 || limit > MaxPageLimit {
		return fmt.Errorf("%w: limit must be between 1 and %d", errs.InvalidInput, MaxPageLimit)
	}
	return nil
}

func OrderBy(column string, order Order) string {
	if order == Desc {
		return column + " DESC"
	}
	return column + " ASC"
}
