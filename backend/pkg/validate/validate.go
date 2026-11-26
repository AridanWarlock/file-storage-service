package validate

import (
	"fmt"

	"file-storage-service/pkg/errs"
)

func V(valid bool, message string) error {
	if valid {
		return nil
	}
	return fmt.Errorf("%w: %s", errs.InvalidInput, message)
}
