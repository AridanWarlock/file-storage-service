package list

import (
	"fmt"
	"net/http"
	"net/url"

	"file-storage-service/internal/domain"
	"file-storage-service/internal/transport/filemeta"
	"file-storage-service/pkg/core"
	"file-storage-service/pkg/errs"
	"file-storage-service/pkg/httpin"
	"file-storage-service/pkg/httpout"
	"file-storage-service/pkg/httpsrv"
)

type handler struct {
	usecase Usecase
	respond *httpout.Responder
}

func Route(usecase Usecase, respond *httpout.Responder) httpsrv.Route {
	h := handler{usecase: usecase, respond: respond}
	return httpsrv.Route{
		Method:  http.MethodGet,
		Path:    "/api/files",
		Handler: h.listFiles,
	}
}

func (h handler) listFiles(w http.ResponseWriter, r *http.Request) {
	in, err := queryInput(r.URL.RawQuery)
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	out, err := h.usecase.ListFiles(r.Context(), in)
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	h.respond.JSON(w, r, http.StatusOK, filemeta.FromFiles(out.Files))
}

func queryInput(rawQuery string) (Input, error) {
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return Input{}, fmt.Errorf("%w: %w", errs.InvalidInput, err)
	}
	var in Input
	for key, values := range query {
		if len(values) != 1 {
			return Input{}, fmt.Errorf("%w: repeated query parameter", errs.InvalidInput)
		}
		switch key {
		case "afterId":
			value, err := httpin.Decimal(values[0], 64)
			if err != nil {
				return Input{}, fmt.Errorf("parse afterId: %w", err)
			}
			id := domain.FileID(value)
			in.AfterID = &id
		case "limit":
			value, err := httpin.Decimal(values[0], 32)
			if err != nil {
				return Input{}, fmt.Errorf("parse limit: %w", err)
			}
			limit := core.PageLimit(value)
			in.Limit = &limit
		default:
			return Input{}, fmt.Errorf("%w: unknown query parameter", errs.InvalidInput)
		}
	}
	return in, nil
}
