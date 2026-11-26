package download

import (
	"mime"
	"net/http"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/httpin"
	"file-storage-service/pkg/httpout"
	"file-storage-service/pkg/httpsrv"
	"file-storage-service/pkg/logger"
)

type handler struct {
	usecase Usecase
	respond *httpout.Responder
	log     *logger.Logger
}

func Route(usecase Usecase, respond *httpout.Responder, log *logger.Logger) httpsrv.Route {
	h := handler{usecase: usecase, respond: respond, log: log}
	return httpsrv.Route{
		Method:  http.MethodGet,
		Path:    "/api/files/{id}/download",
		Handler: h.downloadFile,
	}
}

func (h handler) downloadFile(w http.ResponseWriter, r *http.Request) {
	id, err := httpin.Decimal(r.PathValue("id"), 64)
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	out, err := h.usecase.DownloadFile(r.Context(), Input{ID: domain.FileID(id)})
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	defer func() {
		if err := out.Content.Close(); err != nil {
			h.log.Error("close download", err, map[string]any{"id": id})
		}
	}()

	file := out.File.Attributes()
	w.Header().Set("Content-Type", file.MIMEType())
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{
		"filename": file.OriginalName(),
	}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, file.OriginalName(), file.UploadedAt(), out.Content)
}
