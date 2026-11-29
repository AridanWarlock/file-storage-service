package upload

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"filestorage/internal/domain"
	"filestorage/pkg/httpout"
	"filestorage/pkg/logger"
)

func TestUploadRouteReturnsPerFileResult(t *testing.T) {
	t.Parallel()
	usecase := NewMockUsecase(t)
	usecase.EXPECT().UploadFiles(mock.Anything, mock.Anything).
		Run(func(_ context.Context, input Input) {
			require.Len(t, input.Files, 2)
			content, err := io.ReadAll(input.Files[0].Content)
			require.NoError(t, err)
			require.Equal(t, "one.txt", string(content))
			require.EqualValues(t, 7, input.Files[0].Size)
			require.Equal(t, "two.txt", input.Files[1].Name)
		}).Return(Output{Files: []FileResult{
		{File: createdMeta(t), Name: "one.txt", State: domain.FileLoaded},
		{Name: "two.txt", Err: errors.New("write failed")},
	}}, nil).Once()
	req := multipartRequest(t, "files", testFile{"one.txt", "one.txt"}, testFile{"two.txt", "two.txt"})
	recorder := httptest.NewRecorder()
	log := logger.NewWriter(io.Discard)
	cfg := Config{MaxFiles: 2, MaxFileBytes: 8, MaxBodyBytes: 1024}
	Route(usecase, httpout.NewResponder(log), log, cfg).Handler.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.JSONEq(t, `[{"id":1,"fileName":"one.txt","status":"loaded"},{"fileName":"two.txt","status":"failed","error":"upload_failed"}]`, recorder.Body.String())
}

func TestUploadRouteRejectsWrongField(t *testing.T) {
	t.Parallel()
	req := multipartRequest(t, "other", testFile{"one.txt", "one.txt"})
	recorder := httptest.NewRecorder()
	log := logger.NewWriter(io.Discard)
	cfg := Config{MaxFiles: 2, MaxFileBytes: 8, MaxBodyBytes: 1024}
	Route(NewMockUsecase(t), httpout.NewResponder(log), log, cfg).Handler.ServeHTTP(recorder, req)
	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestUploadRouteRejectsEntireInvalidBatch(t *testing.T) {
	t.Parallel()
	for _, last := range []testFile{
		{"empty.txt", ""},
		{"..", "invalid"},
		{"large.txt", "0123456789"},
	} {
		t.Run(last.name, func(t *testing.T) {
			t.Parallel()
			cfg := Config{MaxFiles: 2, MaxFileBytes: 8, MaxBodyBytes: 1024}
			req := multipartRequest(t, "files", testFile{"ok.txt", "ok"}, last)
			recorder := httptest.NewRecorder()
			log := logger.NewWriter(io.Discard)
			usecase := New(NewMockPostgres(t), NewMockStorage(t), cfg)

			Route(usecase, httpout.NewResponder(log), log, cfg).Handler.ServeHTTP(recorder, req)

			require.Equal(t, http.StatusBadRequest, recorder.Code)
			require.JSONEq(t, `{"error":"invalid request"}`, recorder.Body.String())
		})
	}
}

func TestUploadRouteRejectsOversizedBody(t *testing.T) {
	t.Parallel()
	cfg := Config{MaxFiles: 2, MaxFileBytes: 8, MaxBodyBytes: 16}
	req := multipartRequest(t, "files", testFile{"ok.txt", "ok"})
	recorder := httptest.NewRecorder()
	log := logger.NewWriter(io.Discard)

	Route(NewMockUsecase(t), httpout.NewResponder(log), log, cfg).Handler.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusRequestEntityTooLarge, recorder.Code)
}

type testFile struct {
	name    string
	content string
}

func multipartRequest(t *testing.T, field string, files ...testFile) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, file := range files {
		part, err := writer.CreateFormFile(field, file.name)
		require.NoError(t, err)
		_, err = io.WriteString(part, file.content)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	req := httptest.NewRequest(http.MethodPost, "/api/files", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func TestCreateRouteReturnsCreatedMetadata(t *testing.T) {
	t.Parallel()
	usecase := NewMockUsecase(t)
	usecase.EXPECT().UploadFiles(mock.Anything, mock.Anything).
		Return(Output{Files: []FileResult{{File: createdMeta(t), Name: "one.txt", State: domain.FileLoaded}}}, nil).Once()
	log := logger.NewWriter(io.Discard)
	req := multipartRequest(t, "files", testFile{"one.txt", "one.txt"})
	recorder := httptest.NewRecorder()
	cfg := Config{MaxFiles: 2, MaxFileBytes: 8, MaxBodyBytes: 1024}

	CreateRoute(usecase, httpout.NewResponder(log), log, cfg).Handler.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusCreated, recorder.Code)
	require.JSONEq(t, `[{"id":1,"fileName":"one.txt","fileSize":7,"uploadDate":"2026-11-29T00:00:00Z","mimeType":"text/plain"}]`, recorder.Body.String())
}

func createdMeta(t *testing.T) domain.FileMeta {
	t.Helper()
	file, err := domain.RestoreFileMeta(1, domain.FileMetaInput{
		OriginalName: "one.txt",
		StoredName:   uuid.New(),
		Size:         7,
		MIMEType:     "text/plain",
		UploadedAt:   time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC),
		State:        domain.FileUploading,
	})
	require.NoError(t, err)
	return file
}
