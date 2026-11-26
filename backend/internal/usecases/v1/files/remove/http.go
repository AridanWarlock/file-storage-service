package remove

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/errs"
	"file-storage-service/pkg/httpapi"
)

const maxDeleteBodyBytes = 16 << 10

type failureDTO struct {
	ID   domain.FileID `json:"id"`
	Code string        `json:"code"`
}

type resultDTO struct {
	DeletedIDs []domain.FileID `json:"deletedIds"`
	Errors     []failureDTO    `json:"errors"`
}

func Handler(usecase Usecase, respond *httpapi.Responder, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			respond.Problem(w, r, http.StatusUnsupportedMediaType, "expected application/json")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxDeleteBodyBytes)
		in, err := decodeInput(r.Body)
		if err != nil {
			respond.Error(w, r, err)
			return
		}
		out, err := usecase.DeleteFiles(r.Context(), in)
		if err != nil {
			respond.Error(w, r, err)
			return
		}

		failures := make([]failureDTO, 0, len(out.Failures))
		for _, failure := range out.Failures {
			code := "delete_failed"
			switch {
			case errors.Is(failure.Cause, errs.NotFound):
				code = "not_found"
			case errors.Is(failure.Cause, domain.ErrContentMissing):
				code = "content_missing"
			default:
				logger.ErrorContext(r.Context(), "delete file", "id", failure.ID, "error", failure.Cause)
			}
			failures = append(failures, failureDTO{ID: failure.ID, Code: code})
		}
		respond.JSON(w, r, http.StatusOK, resultDTO{DeletedIDs: out.DeletedIDs, Errors: failures})
	}
}

func decodeInput(body io.Reader) (Input, error) {
	decoder := json.NewDecoder(body)
	var in Input
	if err := decoder.Decode(&in.IDs); err != nil {
		return Input{}, fmt.Errorf("%w: %w", errs.InvalidInput, err)
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); err != io.EOF {
		if err != nil {
			return Input{}, fmt.Errorf("%w: %w", errs.InvalidInput, err)
		}
		return Input{}, fmt.Errorf("%w: unexpected JSON after ID array", errs.InvalidInput)
	}
	return in, nil
}
