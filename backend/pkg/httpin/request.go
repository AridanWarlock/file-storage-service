package httpin

import (
	"fmt"
	"mime"
	"mime/multipart"
	"net/http"
	"strconv"

	"filestorage/pkg/errs"
)

type unwrapper interface{ Unwrap() http.ResponseWriter }

func Int64(value string) (int64, error) {
	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", errs.InvalidInput, err)
	}
	return number, nil
}

func Multipart(w http.ResponseWriter, r *http.Request, limit int64) (*multipart.Reader, error) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" {
		return nil, errs.UnsupportedMediaType
	}
	if r.ContentLength > limit {
		return nil, errs.TooLarge
	}
	for {
		wrapped, ok := w.(unwrapper)
		if !ok {
			break
		}
		w = wrapped.Unwrap()
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	reader, err := r.MultipartReader()
	if err != nil {
		return nil, fmt.Errorf("%w: multipart headers: %w", errs.InvalidInput, err)
	}
	return reader, nil
}
