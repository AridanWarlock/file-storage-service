package remove

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"filestorage/pkg/errs"
	"filestorage/pkg/httpout"
	"filestorage/pkg/httpsrv"
)

type handler struct {
	usecase Usecase
	respond httpout.Responder
}

type response struct {
	ID      int64  `json:"id"`
	Deleted bool   `json:"deleted"`
	Error   string `json:"error,omitempty"`
}

func Route(usecase Usecase, respond httpout.Responder) httpsrv.Route {
	h := handler{usecase: usecase, respond: respond}
	return httpsrv.Route{Method: http.MethodDelete, Version: "v1", Path: "/files", Handler: h.deleteFiles}
}

func (h handler) deleteFiles(w http.ResponseWriter, r *http.Request) {
	if r.URL.RawQuery != "" {
		h.respond.Error(w, r, errs.InvalidInput)
		return
	}
	in, err := decodeIDs(w, r)
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	results, err := h.usecase.DeleteFiles(r.Context(), in)
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	body := make([]response, 0, len(results))
	for _, result := range results {
		entry := response{ID: result.ID, Deleted: result.Err == nil}
		switch {
		case errors.Is(result.Err, errs.NotFound):
			entry.Error = "not_found"
		case result.Err != nil:
			entry.Error = "delete_failed"
		}
		body = append(body, entry)
	}
	h.respond.JSON(w, r, http.StatusOK, body)
}

func decodeIDs(w http.ResponseWriter, r *http.Request) (Input, error) {
	const maxBody = 4 << 10 // 4 KiB
	var in Input
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	if err := decoder.Decode(&in.IDs); err != nil {
		return Input{}, fmt.Errorf("%w: decode file IDs: %w", errs.InvalidInput, err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err != nil {
			return Input{}, fmt.Errorf("%w: read after file IDs: %w", errs.InvalidInput, err)
		}
		return Input{}, fmt.Errorf("%w: expected one array of file IDs", errs.InvalidInput)
	}
	return in, nil
}
