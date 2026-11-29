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
}

type response struct {
	ID       int64  `json:"id,omitempty"`
	FileName string `json:"fileName"`
	Status   string `json:"status"`
	Error    string `json:"error,omitempty"`
}

type limitsResponse struct {
	MaxBodyBytes int64  `json:"maxBodyBytes"`
	MaxBodySize  string `json:"maxBodySize"`
}

func LimitsRoute(respond httpout.Responder, cfg Config) httpsrv.Route {
	limits := limitsResponse{MaxBodyBytes: cfg.MaxBodyBytes, MaxBodySize: formatSizeLimit(cfg.MaxBodyBytes)}
	return httpsrv.Route{
		Method:  http.MethodGet,
		Version: "v1",
		Path:    "/files/upload-limits",
		Handler: func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			respond.JSON(w, r, http.StatusOK, limits)
		},
	}
}

func Route(usecase Usecase, respond httpout.Responder, log logger.Logger, cfg Config) httpsrv.Route {
	h := handler{usecase: usecase, respond: respond, log: log, cfg: cfg}
	return httpsrv.Route{
		Method:  http.MethodPost,
		Version: "v1",
		Path:    "/files",
		Handler: h.uploadFiles,
	}
}

func (h handler) uploadFiles(w http.ResponseWriter, r *http.Request) {
	form, err := h.readForm(w, r)
	if err != nil {
		var maxBytes *http.MaxBytesError
		if errors.Is(err, errs.TooLarge) || errors.As(err, &maxBytes) {
			if r.ProtoMajor == 1 {
				w.Header().Set("Connection", "close")
			}
			err = &errs.RequestError{Cause: errs.TooLarge, Detail: fmt.Sprintf("За одну загрузку можно отправить не более %s. Разделите файлы на несколько загрузок.", formatSizeLimit(h.cfg.MaxBodyBytes))}
		}
		h.respond.Error(w, r, err)
		return
	}
	defer h.removeForm(form)
	headers := form.File["files"]
	if len(form.Value) != 0 || len(form.File) != 1 || len(headers) == 0 {
		h.respond.Error(w, r, &errs.RequestError{Cause: errs.InvalidInput, Detail: "Выберите хотя бы один файл и передайте его в поле files."})
		return
	}
	if len(headers) > h.cfg.MaxFiles {
		h.respond.Error(w, r, &errs.RequestError{Cause: errs.InvalidInput, Detail: fmt.Sprintf("За один запрос можно загрузить до %d файлов.", h.cfg.MaxFiles)})
		return
	}
	in := Input{Files: make([]Part, len(headers))}
	for i, header := range headers {
		reader, err := header.Open()
		if err != nil {
			h.respond.Error(w, r, fmt.Errorf("open multipart file: %w", err))
			return
		}
		in.Files[i] = Part{Name: header.Filename, Size: header.Size, Content: reader}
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
	out.Error = "upload_failed"
	h.log.Error().Err(file.Err).Int64("id", file.ID).Msg("upload file")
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
