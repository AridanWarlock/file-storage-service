package httpout

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"file-storage-service/pkg/errs"
)

type Responder struct {
	logger *slog.Logger
}

func NewResponder(logger *slog.Logger) *Responder {
	return &Responder{logger: logger}
}

func (a *Responder) JSON(w http.ResponseWriter, r *http.Request, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		a.logger.ErrorContext(r.Context(), "write JSON response", "error", err)
	}
}

func (a *Responder) Problem(w http.ResponseWriter, r *http.Request, status int, message string) {
	a.JSON(w, r, status, struct {
		Error string `json:"error"`
	}{Error: message})
}

func (a *Responder) Error(w http.ResponseWriter, r *http.Request, err error) {
	status, message := classify(err)
	if status == http.StatusInternalServerError {
		a.logger.ErrorContext(r.Context(), "handle request", "method", r.Method, "path", r.URL.Path, "error", err)
	}
	a.Problem(w, r, status, message)
}

func classify(err error) (int, string) {
	var maxBytes *http.MaxBytesError
	switch {
	case errors.Is(err, errs.CleanupFailed), errors.Is(err, errs.CommitUnknown):
		return http.StatusInternalServerError, "internal server error"
	case errors.Is(err, errs.TooLarge), errors.As(err, &maxBytes):
		return http.StatusRequestEntityTooLarge, "request exceeds a size limit"
	case errors.Is(err, errs.InvalidInput):
		return http.StatusBadRequest, "invalid request"
	case errors.Is(err, errs.NotFound):
		return http.StatusNotFound, "file not found"
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return http.StatusServiceUnavailable, "request interrupted"
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}
