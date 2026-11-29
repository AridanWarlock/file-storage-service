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
	"filestorage/pkg/sliceutils"
)

const (
	paramLimit  = "limit"
	paramSort   = "sort"
	paramOrder  = "order"
	paramOffset = "offset"
	paramName   = "name"
	paramMIME   = "mime"
	paramFrom   = "from"
	paramTo     = "to"
)

type handler struct {
	usecase Usecase
	respond httpout.Responder
}

type response struct {
	Data  []fileResponse `json:"data"`
	Total int64          `json:"total"`
}

type fileResponse struct {
	ID         int64     `json:"id"`
	FileName   string    `json:"fileName"`
	FileSize   int64     `json:"fileSize"`
	UploadDate time.Time `json:"uploadDate"`
	MIMEType   string    `json:"mimeType"`
}

func Route(usecase Usecase, respond httpout.Responder) httpsrv.Route {
	h := handler{usecase: usecase, respond: respond}
	return httpsrv.Route{
		Method:  http.MethodGet,
		Version: "v1",
		Path:    "/files",
		Handler: h.listFilesMeta,
	}
}

func AllRoute(usecase Usecase, respond httpout.Responder) httpsrv.Route {
	h := handler{usecase: usecase, respond: respond}
	return httpsrv.Route{Method: http.MethodGet, Path: "/files", Handler: h.listAllFiles}
}

func (h handler) listAllFiles(w http.ResponseWriter, r *http.Request) {
	files, err := h.usecase.ListAllFiles(r.Context())
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	h.respond.JSON(w, r, http.StatusOK, sliceutils.Map(files, toResponse))
}

func (h handler) listFilesMeta(w http.ResponseWriter, r *http.Request) {
	in, err := queryInput(r.URL.RawQuery)
	if err != nil {
		h.respond.Error(w, r, fmt.Errorf("%w: %w", errs.InvalidInput, err))
		return
	}
	out, err := h.usecase.ListFiles(r.Context(), in)
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	h.respond.JSON(w, r, http.StatusOK, response{
		Data:  sliceutils.Map(out.Files, toResponse),
		Total: out.Total,
	})
}

func toResponse(file domain.FileMeta) fileResponse {
	return fileResponse{
		ID:         file.ID(),
		FileName:   file.OriginalName(),
		FileSize:   file.Size(),
		UploadDate: file.UploadedAt(),
		MIMEType:   file.MIMEType(),
	}
}

func queryInput(raw string) (Input, error) {
	values, err := url.ParseQuery(raw)
	if err != nil {
		return Input{}, err
	}
	if err := checkParameters(values); err != nil {
		return Input{}, err
	}
	filter, err := parseFilter(values)
	if err != nil {
		return Input{}, err
	}
	offset, err := httpin.ParseInt64(values, paramOffset)
	if err != nil {
		return Input{}, err
	}
	limit, err := httpin.ParseUint(values, paramLimit, 64)
	if err != nil {
		return Input{}, err
	}
	sort := domain.FileSortUploadDate
	order := core.Desc
	if values.Has(paramSort) {
		sort = domain.FileSort(values.Get(paramSort))
	}
	if values.Has(paramOrder) {
		order = core.Order(values.Get(paramOrder))
	}
	in := Input{Query: domain.FileQuery{Sort: sort, Order: order, Filter: filter}}
	if offset != nil {
		in.Offset = core.PageOffset(*offset)
	}
	if limit != nil {
		pageLimit := core.PageLimit(*limit)
		in.Limit = &pageLimit
	}
	return in, nil
}

func checkParameters(values url.Values) error {
	for name, entries := range values {
		if len(entries) != 1 {
			return fmt.Errorf("repeated query parameter %q", name)
		}
		switch name {
		case paramLimit, paramSort, paramOrder, paramOffset, paramName, paramMIME, paramFrom, paramTo:
		default:
			return fmt.Errorf("unknown query parameter %q", name)
		}
	}
	return nil
}

func parseFilter(values url.Values) (domain.FileQueryFilter, error) {
	from, err := httpin.ParseTime(values, paramFrom)
	if err != nil {
		return domain.FileQueryFilter{}, err
	}
	to, err := httpin.ParseTime(values, paramTo)
	if err != nil {
		return domain.FileQueryFilter{}, err
	}
	return domain.FileQueryFilter{
		NameContains: values.Get(paramName),
		MIMEType:     values.Get(paramMIME),
		From:         from,
		To:           to,
	}, nil
}
