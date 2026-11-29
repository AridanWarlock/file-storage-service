package upload

import (
	"errors"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"os"
	"strconv"
	"strings"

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
	headers, err := h.validateForm(form)
	if err != nil {
		h.respond.Error(w, r, err)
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
		var invalid *domain.InvalidFileError
		if errors.As(err, &invalid) {
			detail := fmt.Sprintf("Не удалось принять файл %d (%s): проверьте имя и содержимое.", invalid.Number, invalid.Name)
			err = &errs.RequestError{Cause: err, Detail: detail}
		}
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

func (h handler) validateForm(form *multipart.Form) ([]*multipart.FileHeader, error) {
	headers := form.File["files"]
	if len(form.Value) != 0 || len(form.File) != 1 || len(headers) == 0 {
		return nil, &errs.RequestError{Cause: errs.InvalidInput, Detail: "Выберите хотя бы один файл и передайте его в поле files."}
	}
	if len(headers) > h.cfg.MaxFiles {
		return nil, &errs.RequestError{Cause: errs.InvalidInput, Detail: fmt.Sprintf("За один запрос можно загрузить до %d файлов.", h.cfg.MaxFiles)}
	}
	for i, header := range headers {
		if header.Size == 0 {
			return nil, &errs.RequestError{Cause: errs.InvalidInput, Detail: fmt.Sprintf("Файл %d (%s) пуст.", i+1, header.Filename)}
		}
		if header.Size > h.cfg.MaxFileBytes {
			detail := fmt.Sprintf("Файл %d (%s) слишком большой. Размер одного файла — не более %s.", i+1, header.Filename, formatSizeLimit(h.cfg.MaxFileBytes))
			return nil, &errs.RequestError{Cause: errs.InvalidInput, Detail: detail}
		}
	}
	return headers, nil
}

func formatSizeLimit(bytes int64) string {
	units := [...]string{"Б", "КиБ", "МиБ", "ГиБ", "ТиБ", "ПиБ", "ЭиБ"}
	value := float64(bytes)
	unit := 0
	for value >= 1024 && unit < len(units)-1 {
		value /= 1024
		unit++
	}
	number := strconv.FormatFloat(math.Floor(value*100)/100, 'f', 2, 64)
	number = strings.TrimRight(strings.TrimRight(number, "0"), ".")
	return strings.Replace(number, ".", ",", 1) + " " + units[unit]
}
