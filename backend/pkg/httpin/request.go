package httpin

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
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

func ReadMultipart(w http.ResponseWriter, r *http.Request, limit int64) (*multipart.Form, error) {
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
	const memoryLimit = 1 << 20 // 1 MiB before spooling file content to disk.
	form, err := reader.ReadForm(memoryLimit)
	if errors.Is(err, multipart.ErrMessageTooLarge) {
		return nil, fmt.Errorf("%w: %w", errs.TooLarge, err)
	}
	if err != nil {
		var pathErr *os.PathError
		if errors.As(err, &pathErr) {
			return nil, fmt.Errorf("spool multipart body: %w", err)
		}
		return nil, fmt.Errorf("%w: read multipart body: %w", errs.InvalidInput, err)
	}
	// ReadForm stops at the closing boundary. The request limit includes the epilogue.
	if _, err := io.Copy(io.Discard, r.Body); err != nil {
		return nil, errors.Join(fmt.Errorf("read multipart epilogue: %w", err), form.RemoveAll())
	}
	return form, nil
}
