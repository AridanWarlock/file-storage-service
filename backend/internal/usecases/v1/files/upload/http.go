package upload

import (
	"errors"
	"fmt"
	"io"
	"iter"
	"mime/multipart"
	"net/http"

	"file-storage-service/internal/transport/filemeta"
	"file-storage-service/pkg/errs"
	"file-storage-service/pkg/httpin"
	"file-storage-service/pkg/httpout"
	"file-storage-service/pkg/httpsrv"
)

const MaxBodyBytes = 64 << 20

type handler struct {
	usecase Usecase
	respond *httpout.Responder
}

func Route(usecase Usecase, respond *httpout.Responder) httpsrv.Route {
	h := handler{usecase: usecase, respond: respond}
	return httpsrv.Route{
		Method:  http.MethodPost,
		Path:    "/api/files",
		Handler: h.uploadFiles,
	}
}

func (h handler) uploadFiles(w http.ResponseWriter, r *http.Request) {
	if !httpin.HasMediaType(r, "multipart/form-data") {
		h.respond.Problem(w, r, http.StatusUnsupportedMediaType, "expected multipart/form-data")
		return
	}
	if r.ContentLength > MaxBodyBytes {
		h.respond.Error(w, r, errs.TooLarge)
		return
	}
	httpin.LimitBody(w, r, MaxBodyBytes)
	reader, err := r.MultipartReader()
	if err != nil {
		h.respond.Error(w, r, fmt.Errorf("%w: %w", errs.InvalidInput, err))
		return
	}

	out, err := h.usecase.UploadFiles(r.Context(), Input{Files: multipartFiles(reader, r.Body)})
	if err != nil {
		h.respond.Error(w, r, err)
		return
	}
	h.respond.JSON(w, r, http.StatusCreated, filemeta.FromFiles(out.Files))
}

func multipartFiles(reader *multipart.Reader, body io.Reader) iter.Seq2[File, error] {
	return func(yield func(File, error) bool) {
		for {
			part, err := reader.NextRawPart()
			if err == io.EOF {
				// The multipart parser stops at its final boundary. The request limit includes the epilogue.
				if _, err := io.Copy(io.Discard, body); err != nil {
					yield(File{}, fmt.Errorf("%w: read multipart epilogue: %w", errs.InvalidInput, err))
				}
				return
			}
			if err != nil {
				yield(File{}, fmt.Errorf("%w: %w", errs.InvalidInput, err))
				return
			}
			name := part.FileName()
			if part.FormName() != "files" || name == "" || part.Header.Get("Content-Transfer-Encoding") != "" {
				yield(File{}, fmt.Errorf("%w: expected a file in the files field", errs.InvalidInput))
				return
			}
			if !yield(File{Name: name, Content: multipartContent{part}}, nil) {
				return
			}
		}
	}
}

type multipartContent struct {
	part *multipart.Part
}

func (content multipartContent) Read(p []byte) (int, error) {
	n, err := content.part.Read(p)
	if err != nil && !errors.Is(err, io.EOF) {
		return n, fmt.Errorf("%w: %w", errs.InvalidInput, err)
	}
	return n, err
}
