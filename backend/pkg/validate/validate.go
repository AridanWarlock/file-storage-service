package validate

import (
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"

	"filestorage/pkg/errs"
)

var V = validator.New(validator.WithRequiredStructEnabled())

func Check(causes ...error) error {
	if err := errors.Join(causes...); err != nil {
		return fmt.Errorf("%w: %w", errs.InvalidInput, err)
	}
	return nil
}

func CheckStruct(value any) error {
	return Check(V.Struct(value))
}
