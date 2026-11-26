package httpout

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"file-storage-service/pkg/errs"
	"file-storage-service/pkg/logger"
)

type Responder struct {
	log *logger.Logger
}

func NewResponder(log *logger.Logger) *Responder {
	return &Responder{log: log}
}

func (a *Responder) JSON(w http.ResponseWriter, r *http.Request, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		a.log.Error("write JSON response", err, map[string]any{
			"method": r.Method,
			"path":   r.URL.Path,
		})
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
		a.log.Error("handle request", err, map[string]any{
			"method": r.Method,
			"path":   r.URL.Path,
		})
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
