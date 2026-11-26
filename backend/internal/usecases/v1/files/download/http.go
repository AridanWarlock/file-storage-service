package download

import (
	"log/slog"
	"mime"
	"net/http"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/httpin"
	"file-storage-service/pkg/httpout"
	"file-storage-service/pkg/httpsrv"
)

type handler struct {
	usecase Usecase
	respond *httpout.Responder
	logger  *slog.Logger
}

func Route(usecase Usecase, respond *httpout.Responder, logger *slog.Logger) httpsrv.Route {
	h := handler{usecase: usecase, respond: respond, logger: logger}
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
			h.logger.ErrorContext(r.Context(), "close download", "id", id, "error", err)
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
