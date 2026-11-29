package domain

import (
	"errors"
	"fmt"
)

var ErrContentMissing = errors.New("file content is missing")

type InvalidFileError struct {
	Number int
	Name   string
	Cause  error
}

func (e *InvalidFileError) Error() string {
	return fmt.Sprintf("prepare file %d: %v", e.Number, e.Cause)
}

func (e *InvalidFileError) Unwrap() error { return e.Cause }
