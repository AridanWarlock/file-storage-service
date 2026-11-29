package httpout

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"filestorage/pkg/errs"
	"filestorage/pkg/logger"
)

type Responder interface {
	JSON(w http.ResponseWriter, request *http.Request, status int, value any)
	Problem(w http.ResponseWriter, request *http.Request, status int, message string)
	Error(w http.ResponseWriter, request *http.Request, err error)
}

type responder struct {
	log logger.Logger
}

func NewResponder(log logger.Logger) Responder {
	return &responder{log: log}
}

func (r *responder) JSON(w http.ResponseWriter, request *http.Request, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		r.log.Error().Err(err).Str("method", request.Method).Str("path", request.URL.Path).Msg("write JSON response")
	}
}

func (r *responder) Problem(w http.ResponseWriter, request *http.Request, status int, message string) {
	r.JSON(w, request, status, struct {
		Error string `json:"error"`
	}{Error: message})
}

func (r *responder) Error(w http.ResponseWriter, request *http.Request, err error) {
	status, message := classify(err)
	if status >= http.StatusInternalServerError {
		r.log.Error().Err(err).Str("method", request.Method).Str("path", request.URL.Path).Msg("handle request")
	}
	var public *errs.RequestError
	if status < 500 && errors.As(err, &public) {
		r.JSON(w, request, status, struct {
			Error  string `json:"error"`
			Detail string `json:"detail"`
		}{message, public.Detail})
		return
	}
	r.Problem(w, request, status, message)
}

func classify(err error) (int, string) {
	var maxBytes *http.MaxBytesError
	switch {
	case errors.Is(err, errs.TooLarge), errors.As(err, &maxBytes):
		return http.StatusRequestEntityTooLarge, "request exceeds a size limit"
	case errors.Is(err, errs.InvalidInput):
		return http.StatusBadRequest, "invalid request"
	case errors.Is(err, errs.NotFound):
		return http.StatusNotFound, "file not found"
	case errors.Is(err, errs.Conflict):
		return http.StatusConflict, "request conflicts with the current state"
	case errors.Is(err, errs.UnsupportedMediaType):
		return http.StatusUnsupportedMediaType, "unsupported content type"
	case errors.Is(err, errs.CommitUnknown):
		return http.StatusInternalServerError, "internal server error"
	case errors.Is(err, errs.Unavailable), errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return http.StatusServiceUnavailable, "service unavailable"
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}
