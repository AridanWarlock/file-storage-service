package core

import (
	"fmt"

	"filestorage/pkg/errs"
)

type PageLimit uint64

const MaxPageLimit PageLimit = 1000

type Order string

const (
	Asc  Order = "asc"
	Desc Order = "desc"
)

func (l PageLimit) Validate() error {
	if l == 0 || l > MaxPageLimit {
		return fmt.Errorf("%w: limit must be between 1 and %d", errs.InvalidInput, MaxPageLimit)
	}
	return nil
}

type PageOffset int64

type Page struct {
	limit  PageLimit
	offset PageOffset
}

func NewPage(limit PageLimit, offset PageOffset) (Page, error) {
	if err := limit.Validate(); err != nil {
		return Page{}, err
	}
	if offset < 0 {
		return Page{}, fmt.Errorf("%w: offset must be nonnegative", errs.InvalidInput)
	}
	return Page{limit: limit, offset: offset}, nil
}

func (p Page) Limit() PageLimit   { return p.limit }
func (p Page) Offset() PageOffset { return p.offset }
