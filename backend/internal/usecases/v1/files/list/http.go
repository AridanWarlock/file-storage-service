package list

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"file-storage-service/internal/domain"
	"file-storage-service/internal/transport/filemeta"
	"file-storage-service/pkg/core"
	"file-storage-service/pkg/errs"
	"file-storage-service/pkg/httpapi"
)

func Handler(usecase Usecase, respond *httpapi.Responder) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		in, err := queryInput(r.URL.RawQuery)
		if err != nil {
			respond.Error(w, r, err)
			return
		}
		out, err := usecase.ListFiles(r.Context(), in)
		if err != nil {
			respond.Error(w, r, err)
			return
		}
		respond.JSON(w, r, http.StatusOK, filemeta.FromFiles(out.Files))
	}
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
			value, err := strconv.ParseInt(values[0], 10, 64)
			if err != nil {
				return Input{}, fmt.Errorf("%w: invalid afterId", errs.InvalidInput)
			}
			id := domain.FileID(value)
			in.AfterID = &id
		case "limit":
			value, err := strconv.ParseInt(values[0], 10, 32)
			if err != nil {
				return Input{}, fmt.Errorf("%w: invalid limit", errs.InvalidInput)
			}
			limit := core.PageLimit(value)
			in.Limit = &limit
		default:
			return Input{}, fmt.Errorf("%w: unknown query parameter", errs.InvalidInput)
		}
	}
	return in, nil
}
