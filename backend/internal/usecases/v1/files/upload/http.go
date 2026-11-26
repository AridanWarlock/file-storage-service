package upload

import (
	"fmt"
	"net/http"
	"time"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
	"filestorage/pkg/httpin"
	"filestorage/pkg/httpout"
	"filestorage/pkg/httpsrv"
)

const MaxBodyBytes = 64 << 20 // 64 MiB including multipart overhead.

type handler struct {
	usecase Usecase
	respond httpout.Responder
}

type fileResponse struct {
	ID         domain.FileID `json:"id"`
	FileName   string        `json:"fileName"`
	FileSize   int64         `json:"fileSize"`
	UploadDate time.Time     `json:"uploadDate"`
	MIMEType   string        `json:"mimeType"`
}

func Route(usecase Usecase, respond httpout.Responder) httpsrv.Route {
	h := handler{usecase: usecase, respond: respond}
	return httpsrv.Route{Method: http.MethodPost, Version: "v1", Path: "/files", Handler: h.uploadFiles}
}

func (h handler) uploadFiles(w http.ResponseWriter, r *http.Request) {
	form, err := httpin.ReadMultipart(w, r, MaxBodyBytes)
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	defer func() { _ = form.RemoveAll() }()

	headers := form.File["files"]
	if len(form.Value) != 0 || len(form.File) != 1 || len(headers) == 0 {
		h.respond.Error(w, r, fmt.Errorf("%w: expected file parts in the files field", errs.InvalidInput))
		return
	}
	if len(headers) > MaxFiles {
		h.respond.Error(w, r, errs.TooLarge)
		return
	}
	input := Input{Files: make([]File, 0, len(headers))}
	for _, header := range headers {
		if header.Size > MaxFileBytes {
			h.respond.Error(w, r, errs.TooLarge)
			return
		}
		reader, err := header.Open()
		if err != nil {
			h.respond.Error(w, r, fmt.Errorf("open multipart file: %w", err))
			return
		}
		defer func() { _ = reader.Close() }()
		input.Files = append(input.Files, File{Name: header.Filename, Content: reader})
	}

	out, err := h.usecase.UploadFiles(r.Context(), input)
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	response := make([]fileResponse, len(out.Files))
	for i, file := range out.Files {
		a := file.Attributes()
		response[i] = fileResponse{
			ID: file.ID(), FileName: a.OriginalName(), FileSize: a.Size(),
			UploadDate: a.UploadedAt(), MIMEType: a.MIMEType(),
		}
	}
	h.respond.JSON(w, r, http.StatusAccepted, response)
}
