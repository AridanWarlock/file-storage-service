package upload

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
	"filestorage/pkg/httpin"
	"filestorage/pkg/httpout"
	"filestorage/pkg/httpsrv"
	"filestorage/pkg/logger"
)

type handler struct {
	usecase Usecase
	respond httpout.Responder
	log     logger.Logger
	cfg     Config
	active  chan struct{}
}

type response struct {
	ID       int64  `json:"id,omitempty"`
	FileName string `json:"fileName"`
	Status   string `json:"status"`
	Error    string `json:"error,omitempty"`
}

func Route(usecase Usecase, respond httpout.Responder, log logger.Logger, cfg Config) httpsrv.Route {
	h := handler{usecase: usecase, respond: respond, log: log, cfg: cfg, active: make(chan struct{}, cfg.MaxConcurrent)}
	return httpsrv.Route{
		Method:  http.MethodPost,
		Version: "v1",
		Path:    "/files",
		Handler: h.uploadFiles,
	}
}

func (h handler) uploadFiles(w http.ResponseWriter, r *http.Request) {
	select {
	case h.active <- struct{}{}:
		defer func() { <-h.active }()
	default:
		w.Header().Set("Retry-After", "1")
		h.respond.Problem(w, r, http.StatusTooManyRequests, "too many active uploads")
		return
	}
	form, err := h.readForm(w, r)
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	defer h.removeForm(form)
	headers := form.File["files"]
	if len(form.Value) != 0 || len(form.File) != 1 || len(headers) == 0 {
		h.respond.Error(w, r, fmt.Errorf("%w: expected file parts in the files field", errs.InvalidInput))
		return
	}
	if len(headers) > h.cfg.MaxFiles {
		h.respond.Error(w, r, errs.TooLarge)
		return
	}
	in := Input{Files: make([]UploadFile, len(headers))}
	for i, header := range headers {
		in.Files[i] = UploadFile{Name: header.Filename, Size: header.Size}
		if header.Size > h.cfg.MaxFileBytes {
			in.Files[i].Err = errs.TooLarge
			continue
		}
		reader, err := header.Open()
		if err != nil {
			in.Files[i].Err = fmt.Errorf("open multipart file: %w", err)
			continue
		}
		in.Files[i].Content = reader
		defer func() {
			if err := reader.Close(); err != nil {
				h.log.Warn().Err(err).Msg("close multipart file")
			}
		}()
	}
	out, err := h.usecase.UploadFiles(r.Context(), in)
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	res := make([]response, len(out.Files))
	for i, file := range out.Files {
		res[i] = h.fileResponse(file)
	}
	h.respond.JSON(w, r, http.StatusOK, res)
}

func (h handler) fileResponse(file FileResult) response {
	out := response{ID: file.ID, FileName: file.Name, Status: string(file.State)}
	if file.Err == nil {
		return out
	}
	if file.State == domain.FileUploading {
		h.log.Error().Err(file.Err).Int64("id", file.ID).Msg("finish upload during recovery")
		return out
	}
	out.Status = "failed"
	switch {
	case errors.Is(file.Err, errs.TooLarge):
		out.Error = "file_too_large"
	case errors.Is(file.Err, errs.InvalidInput):
		out.Error = "invalid_file"
	default:
		out.Error = "upload_failed"
		h.log.Error().Err(file.Err).Int64("id", file.ID).Msg("upload file")
	}
	return out
}

func (h handler) readForm(w http.ResponseWriter, r *http.Request) (*multipart.Form, error) {
	reader, err := httpin.Multipart(w, r, h.cfg.MaxBodyBytes)
	if err != nil {
		return nil, err
	}
	form, err := reader.ReadForm(1 << 20) // 1 MiB in memory, then spool to disk.
	if errors.Is(err, multipart.ErrMessageTooLarge) {
		return nil, fmt.Errorf("%w: %w", errs.TooLarge, err)
	}
	if err != nil {
		var pathErr *os.PathError
		if errors.As(err, &pathErr) {
			return nil, fmt.Errorf("spool multipart body: %w", err)
		}
		return nil, fmt.Errorf("%w: read multipart body: %w", errs.InvalidInput, err)
	}
	if _, err := io.Copy(io.Discard, r.Body); err != nil {
		h.removeForm(form)
		return nil, fmt.Errorf("read multipart epilogue: %w", err)
	}
	return form, nil
}

func (h handler) removeForm(form *multipart.Form) {
	if err := form.RemoveAll(); err != nil {
		h.log.Warn().Err(err).Msg("remove multipart spool")
	}
}
