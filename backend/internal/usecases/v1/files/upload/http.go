package upload

import (
	"errors"
	"fmt"
	"io"
	"iter"
	"mime"
	"mime/multipart"
	"net/http"

	"file-storage-service/internal/transport/filemeta"
	"file-storage-service/pkg/errs"
	"file-storage-service/pkg/httpapi"
)

const MaxBodyBytes = 64 << 20

func Handler(usecase Usecase, respond *httpapi.Responder) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "multipart/form-data" {
			respond.Problem(w, r, http.StatusUnsupportedMediaType, "expected multipart/form-data")
			return
		}
		if r.ContentLength > MaxBodyBytes {
			respond.Error(w, r, errs.TooLarge)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
		reader, err := r.MultipartReader()
		if err != nil {
			respond.Error(w, r, fmt.Errorf("%w: %w", errs.InvalidInput, err))
			return
		}

		out, err := usecase.UploadFiles(r.Context(), Input{Files: multipartFiles(reader)})
		if err != nil {
			respond.Error(w, r, err)
			return
		}
		respond.JSON(w, r, http.StatusCreated, filemeta.FromFiles(out.Files))
	}
}

func multipartFiles(reader *multipart.Reader) iter.Seq2[File, error] {
	return func(yield func(File, error) bool) {
		for {
			part, err := reader.NextRawPart()
			if err == io.EOF {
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
