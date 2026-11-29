package download

import (
	"io"
	"mime"
	"net/http"

	"filestorage/pkg/httpin"
	"filestorage/pkg/httpout"
	"filestorage/pkg/httpsrv"
	"filestorage/pkg/logger"
)

type handler struct {
	usecase Usecase
	respond httpout.Responder
	log     logger.Logger
}

func ArchiveRoute(archive *Archive, respond httpout.Responder, log logger.Logger) httpsrv.Route {
	return httpsrv.Route{
		Method:  http.MethodGet,
		Version: "v1",
		Path:    "/files/archive",
		Handler: func(w http.ResponseWriter, r *http.Request) {
			start := func() io.Writer {
				w.Header().Set("Content-Type", "application/zip")
				w.Header().Set("Content-Disposition", `attachment; filename="files.zip"`)
				w.Header().Set("Cache-Control", "no-store")
				w.WriteHeader(http.StatusOK)
				return w
			}
			if r.Method == http.MethodHead {
				start()
				return
			}
			started := false
			err := archive.Stream(r.Context(), func() io.Writer {
				started = true
				return start()
			})
			if err == nil {
				return
			}
			if !started {
				respond.Error(w, r, err)
				return
			}
			if r.Context().Err() == nil {
				log.Error().Err(err).Msg("stream file archive")
			}
			panic(http.ErrAbortHandler)
		},
	}
}

func Route(usecase Usecase, respond httpout.Responder, log logger.Logger) httpsrv.Route {
	h := handler{usecase: usecase, respond: respond, log: log}
	return httpsrv.Route{
		Method:  http.MethodGet,
		Version: "v1",
		Path:    "/files/{id}/download",
		Handler: h.downloadFile,
	}
}

func (h handler) downloadFile(w http.ResponseWriter, r *http.Request) {
	id, err := httpin.Int64(r.PathValue("id"))
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	out, err := h.usecase.DownloadFile(r.Context(), Input{ID: id})
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	defer func() {
		if err := out.Content.Close(); err != nil {
			h.log.Error().Err(err).Int64("id", id).Msg("close download")
		}
	}()

	file := out.File
	w.Header().Set("Content-Type", file.MIMEType())
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{
		"filename": file.OriginalName(),
	}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, file.OriginalName(), file.UploadedAt(), out.Content)
}
