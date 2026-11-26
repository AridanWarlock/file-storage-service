package download

import (
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"strconv"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/errs"
	"file-storage-service/pkg/httpapi"
)

func Handler(usecase Usecase, respond *httpapi.Responder, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			respond.Error(w, r, fmt.Errorf("%w: invalid file ID", errs.InvalidInput))
			return
		}
		out, err := usecase.DownloadFile(r.Context(), Input{ID: domain.FileID(id)})
		if err != nil {
			respond.Error(w, r, err)
			return
		}
		defer func() {
			if err := out.Content.Close(); err != nil {
				logger.ErrorContext(r.Context(), "close download", "id", id, "error", err)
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
}
