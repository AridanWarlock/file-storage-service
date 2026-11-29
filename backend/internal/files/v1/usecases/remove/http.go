package remove

import (
	"net/http"

	"filestorage/pkg/errs"
	"filestorage/pkg/httpin"
	"filestorage/pkg/httpout"
	"filestorage/pkg/httpsrv"
)

type handler struct {
	usecase Usecase
	respond httpout.Responder
}

type request struct {
	IDs []int64 `json:"ids"`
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

	const maxBody = 4 << 10 // 4 KiB
	var req request
	if err := httpin.DecodeJSON(w, r, &req, maxBody); err != nil {
		h.respond.Error(w, r, err)
		return
	}
	ids, err := h.usecase.DeleteFiles(r.Context(), Input{IDs: req.IDs})
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}

	scheduled := make(map[int64]bool, len(ids))
	for _, id := range ids {
		scheduled[id] = true
	}
	body := make([]response, 0, len(req.IDs))
	for _, id := range req.IDs {
		result := response{ID: id, Deleted: scheduled[id]}
		if !result.Deleted {
			result.Error = "not_found"
		}
		body = append(body, result)
	}
	h.respond.JSON(w, r, http.StatusOK, body)
}
