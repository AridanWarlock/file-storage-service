package list

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
	"filestorage/pkg/errs"
	"filestorage/pkg/httpin"
	"filestorage/pkg/httpout"
	"filestorage/pkg/httpsrv"
)

type handler struct {
	usecase Usecase
	respond httpout.Responder
}

type fileResponse struct {
	ID         domain.FileID `json:"id"`
	FileName   string        `json:"fileName"`
	FileSize   int64         `json:"fileSize"`
	UploadDate time.Time     `json:"uploadDate"`
	MIMEType   string        `json:"mimeType"`
}

func Route(usecase Usecase, respond httpout.Responder) httpsrv.Route {
	h := handler{usecase: usecase, respond: respond}
	return httpsrv.Route{Method: http.MethodGet, Version: "v1", Path: "/files", Handler: h.listFiles}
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
	response := make([]fileResponse, len(out.Files))
	for i, file := range out.Files {
		a := file.Attributes()
		response[i] = fileResponse{
			ID: file.ID(), FileName: a.OriginalName(), FileSize: a.Size(),
			UploadDate: a.UploadedAt(), MIMEType: a.MIMEType(),
		}
	}
	h.respond.JSON(w, r, http.StatusOK, response)
}

func queryInput(rawQuery string) (Input, error) {
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return Input{}, fmt.Errorf("%w: %w", errs.InvalidInput, err)
	}
	in := Input{Filter: domain.FileQuery{Sort: domain.SortUploadDate, Descending: true}}
	for key, values := range query {
		if len(values) != 1 {
			return Input{}, fmt.Errorf("%w: repeated query parameter", errs.InvalidInput)
		}
		value := values[0]
		switch key {
		case "afterId", "limit", "offset":
			if err := setNumber(&in, key, value); err != nil {
				return Input{}, err
			}
		case "from", "to":
			parsed, err := time.Parse(time.RFC3339, value)
			if err != nil {
				return Input{}, fmt.Errorf("%w: %s must be RFC3339: %w", errs.InvalidInput, key, err)
			}
			if key == "from" {
				in.Filter.From = &parsed
			} else {
				in.Filter.To = &parsed
			}
		case "sort":
			if value == "" {
				return Input{}, fmt.Errorf("%w: empty sort", errs.InvalidInput)
			}
			in.Filter.Sort = domain.FileSort(value)
		case "order":
			if value != "asc" && value != "desc" {
				return Input{}, fmt.Errorf("%w: order must be asc or desc", errs.InvalidInput)
			}
			in.Filter.Descending = value == "desc"
		case "name":
			in.Filter.NameContains = value
		case "mime":
			in.Filter.MIMEType = value
		default:
			return Input{}, fmt.Errorf("%w: unknown query parameter", errs.InvalidInput)
		}
	}
	return in, nil
}

func setNumber(in *Input, key, value string) error {
	number, err := httpin.Int64(value)
	if err != nil {
		return fmt.Errorf("parse %s: %w", key, err)
	}
	switch key {
	case "afterId":
		id := domain.FileID(number)
		in.Filter.AfterID = &id
	case "limit":
		if number < 1 || number > 1000 {
			return fmt.Errorf("%w: limit must be between 1 and 1000", errs.InvalidInput)
		}
		limit := core.PageLimit(number)
		in.Limit = &limit
	case "offset":
		if number < 0 {
			return fmt.Errorf("%w: offset must be non-negative", errs.InvalidInput)
		}
		in.Filter.Offset = uint64(number)
	}
	return nil
}
