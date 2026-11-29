package validate

import (
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"

	"filestorage/pkg/errs"
)

var V = validator.New(validator.WithRequiredStructEnabled())

var privateFields = validator.New(validator.WithRequiredStructEnabled(), validator.WithPrivateFieldValidation())

func Check(causes ...error) error {
	if err := errors.Join(causes...); err != nil {
		return fmt.Errorf("%w: %w", errs.InvalidInput, err)
	}
	return nil
}

func CheckStruct(value any) error {
	return Check(V.Struct(value))
}

func CheckPrivateStruct(value any) error {
	return Check(privateFields.Struct(value))
}
