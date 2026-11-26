package remove

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/errs"
	"file-storage-service/pkg/httpin"
	"file-storage-service/pkg/httpout"
	"file-storage-service/pkg/httpsrv"
)

const maxDeleteBodyBytes = 16 << 10

type failureResponse struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
}

type response struct {
	DeletedIDs []int64           `json:"deletedIds"`
	Errors     []failureResponse `json:"errors"`
}

type handler struct {
	usecase Usecase
	respond *httpout.Responder
	logger  *slog.Logger
}

func Route(usecase Usecase, respond *httpout.Responder, logger *slog.Logger) httpsrv.Route {
	h := handler{usecase: usecase, respond: respond, logger: logger}
	return httpsrv.Route{
		Method:  http.MethodDelete,
		Path:    "/api/files",
		Handler: h.deleteFiles,
	}
}

func (h handler) deleteFiles(w http.ResponseWriter, r *http.Request) {
	if !httpin.HasMediaType(r, "application/json") {
		h.respond.Problem(w, r, http.StatusUnsupportedMediaType, "expected application/json")
		return
	}

	var request []int64
	if err := httpin.DecodeJSON(w, r, maxDeleteBodyBytes, &request); err != nil {
		h.respond.Error(w, r, err)
		return
	}
	if request == nil {
		h.respond.Error(w, r, fmt.Errorf("%w: expected an array of file IDs", errs.InvalidInput))
		return
	}
	ids := make([]domain.FileID, len(request))
	for i, id := range request {
		ids[i] = domain.FileID(id)
	}
	out, err := h.usecase.DeleteFiles(r.Context(), Input{IDs: ids})
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}

	res := response{
		DeletedIDs: make([]int64, len(out.DeletedIDs)),
		Errors:     make([]failureResponse, 0, len(out.Failures)),
	}
	for i, id := range out.DeletedIDs {
		res.DeletedIDs[i] = int64(id)
	}
	for _, failure := range out.Failures {
		code := "delete_failed"
		switch {
		case errors.Is(failure.Cause, errs.NotFound):
			code = "not_found"
		case errors.Is(failure.Cause, domain.ErrContentMissing):
			code = "content_missing"
		default:
			h.logger.ErrorContext(r.Context(), "delete file", "id", failure.ID, "error", failure.Cause)
		}
		res.Errors = append(res.Errors, failureResponse{ID: int64(failure.ID), Code: code})
	}
	h.respond.JSON(w, r, http.StatusOK, res)
}
