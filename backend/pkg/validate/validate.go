package validate

import (
	"fmt"

	"github.com/go-playground/validator/v10"

	"filestorage/pkg/errs"
)

var V = validator.New(validator.WithRequiredStructEnabled())

func Check(err error) error {
	if err != nil {
		return fmt.Errorf("%w: %w", errs.InvalidInput, err)
	}
	return nil
}
