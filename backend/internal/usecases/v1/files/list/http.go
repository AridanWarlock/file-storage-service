package list

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
	"filestorage/pkg/errs"
	"filestorage/pkg/httpout"
	"filestorage/pkg/httpsrv"
	"filestorage/pkg/sliceutils"
)

const (
	paramLimit  = "limit"
	paramSort   = "sort"
	paramOrder  = "order"
	paramCursor = "cursor"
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
	if out.Next != nil {
		data, err := json.Marshal(out.Next)
		if err != nil {
			h.respond.Error(w, r, fmt.Errorf("encode next cursor: %w", err))
			return
		}
		w.Header().Set("X-Next-Cursor", base64.RawURLEncoding.EncodeToString(data))
	}
	h.respond.JSON(w, r, http.StatusOK, sliceutils.Map(out.Files, toResponse))
}

func toResponse(file domain.FileMeta) response {
	return response{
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
	after, err := parseCursor(values.Get(paramCursor))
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
	in := Input{Query: domain.FileQuery{Sort: sort, Order: order, Filter: filter, After: after}}
	if values.Has(paramLimit) {
		limit, err := strconv.ParseUint(values.Get(paramLimit), 10, 64)
		if err != nil {
			return Input{}, fmt.Errorf("parse limit: %w", err)
		}
		in.Limit = &limit
	}
	return in, nil
}

func checkParameters(values url.Values) error {
	for name, entries := range values {
		if len(entries) != 1 {
			return fmt.Errorf("repeated query parameter %q", name)
		}
		switch name {
		case paramLimit, paramSort, paramOrder, paramCursor, paramName, paramMIME, paramFrom, paramTo:
		default:
			return fmt.Errorf("unknown query parameter %q", name)
		}
	}
	return nil
}

func parseFilter(values url.Values) (domain.FileQueryFilter, error) {
	from, err := parseTime(values, paramFrom)
	if err != nil {
		return domain.FileQueryFilter{}, err
	}
	to, err := parseTime(values, paramTo)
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

func parseTime(values url.Values, name string) (*time.Time, error) {
	if !values.Has(name) {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, values.Get(name))
	if err != nil {
		return nil, fmt.Errorf("parse %s as RFC3339: %w", name, err)
	}
	return &t, nil
}

func parseCursor(value string) (*domain.FileCursor, error) {
	if value == "" {
		return nil, nil
	}
	if len(value) > 4096 {
		return nil, errors.New("cursor exceeds maximum length")
	}
	data, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, fmt.Errorf("decode cursor: %w", err)
	}
	var cursor domain.FileCursor
	if err := json.Unmarshal(data, &cursor); err != nil {
		return nil, fmt.Errorf("parse cursor: %w", err)
	}
	return &cursor, nil
}
