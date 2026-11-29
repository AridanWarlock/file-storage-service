package httpin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"filestorage/pkg/errs"
)

func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any, limit int64) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return fmt.Errorf("%w: decode JSON: %w", errs.InvalidInput, err)
	}

	var trailing json.RawMessage
	err := decoder.Decode(&trailing)
	switch {
	case errors.Is(err, io.EOF):
		return nil
	case err != nil:
		return fmt.Errorf("%w: read after JSON: %w", errs.InvalidInput, err)
	default:
		return fmt.Errorf("%w: expected one JSON value", errs.InvalidInput)
	}
}
