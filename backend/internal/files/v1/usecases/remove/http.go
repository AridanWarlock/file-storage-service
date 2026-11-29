package remove

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"filestorage/pkg/errs"
	"filestorage/pkg/httpin"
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
	return httpsrv.Route{Method: http.MethodDelete, Path: "/files", Handler: h.deleteFiles}
}

func VersionedRoute(usecase Usecase, respond httpout.Responder) httpsrv.Route {
	h := handler{usecase: usecase, respond: respond}
	return httpsrv.Route{Method: http.MethodDelete, Version: "v1", Path: "/files", Handler: h.deleteFilesV1}
}

func (h handler) deleteFiles(w http.ResponseWriter, r *http.Request) {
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

func (h handler) deleteFilesV1(w http.ResponseWriter, r *http.Request) {
	in, err := parseIDs(r.URL.RawQuery)
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	if r.ContentLength != 0 {
		h.respond.Error(w, r, fmt.Errorf("%w: send file IDs in the query", errs.InvalidInput))
		return
	}
	if err := h.usecase.ScheduleDeletion(r.Context(), in); err != nil {
		h.respond.Error(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseIDs(raw string) (Input, error) {
	query, err := url.ParseQuery(raw)
	values := query["ids"]
	if err != nil || len(query) != 1 || len(values) != 1 {
		return Input{}, fmt.Errorf("%w: expected an ids query parameter", errs.InvalidInput)
	}
	parts := strings.SplitN(values[0], ",", MaxIDs+1)
	if len(parts) > MaxIDs {
		return Input{}, fmt.Errorf("%w: too many file IDs", errs.InvalidInput)
	}
	ids := make([]int64, len(parts))
	for i, part := range parts {
		id, err := httpin.Int64(part)
		if err != nil {
			return Input{}, err
		}
		ids[i] = id
	}
	return Input{IDs: ids}, nil
}
