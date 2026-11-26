package remove

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
	"filestorage/pkg/httpin"
	"filestorage/pkg/httpout"
	"filestorage/pkg/httpsrv"
)

type handler struct {
	usecase Usecase
	respond httpout.Responder
}

func Route(usecase Usecase, respond httpout.Responder) httpsrv.Route {
	h := handler{usecase: usecase, respond: respond}
	return httpsrv.Route{Method: http.MethodDelete, Version: "v1", Path: "/files", Handler: h.deleteFiles}
}

func (h handler) deleteFiles(w http.ResponseWriter, r *http.Request) {
	in, err := parseIDs(r.URL.RawQuery)
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	if r.ContentLength != 0 {
		h.respond.Error(w, r, fmt.Errorf("%w: send file IDs in the query", errs.InvalidInput))
		return
	}
	if err := h.usecase.DeleteFiles(r.Context(), in); err != nil {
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
	ids := make([]domain.FileID, len(parts))
	for i, part := range parts {
		id, err := httpin.Int64(part)
		if err != nil {
			return Input{}, err
		}
		ids[i] = domain.FileID(id)
	}
	return Input{IDs: ids}, nil
}
