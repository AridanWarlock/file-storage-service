package httpin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"

	"file-storage-service/pkg/errs"
)

func HasMediaType(r *http.Request, expected string) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return err == nil && mediaType == expected
}

func LimitBody(w http.ResponseWriter, r *http.Request, limit int64) {
	for {
		wrapped, ok := w.(interface{ Unwrap() http.ResponseWriter })
		if !ok {
			break
		}
		w = wrapped.Unwrap()
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
}

func DecodeJSON(w http.ResponseWriter, r *http.Request, limit int64, dst any) error {
	LimitBody(w, r, limit)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return fmt.Errorf("%w: decode JSON body: %w", errs.InvalidInput, err)
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		if err == nil {
			err = errors.New("unexpected JSON after request body")
		}
		return fmt.Errorf("%w: %w", errs.InvalidInput, err)
	}
	return nil
}

func Decimal(value string, bitSize int) (int64, error) {
	number, err := strconv.ParseInt(value, 10, bitSize)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", errs.InvalidInput, err)
	}
	return number, nil
}
