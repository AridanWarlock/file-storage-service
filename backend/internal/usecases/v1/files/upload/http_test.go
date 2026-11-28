package upload

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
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
			require.ErrorIs(t, input.Files[1].Err, errs.TooLarge)
		}).Return(Output{Files: []FileResult{
		{ID: 1, Name: "one.txt", State: domain.FileLoaded},
		{Name: "oversized.txt", Err: errs.TooLarge},
	}}, nil).Once()
	req := multipartRequest(t, "files", "one.txt", "oversized.txt")
	recorder := httptest.NewRecorder()
	log := logger.NewWriter(io.Discard)
	cfg := Config{MaxFiles: 2, MaxConcurrent: 1, MaxFileBytes: 8, MaxBodyBytes: 1024}
	Route(usecase, httpout.NewResponder(log), log, cfg).Handler.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.JSONEq(t, `[{"id":1,"fileName":"one.txt","status":"loaded"},{"fileName":"oversized.txt","status":"failed","error":"file_too_large"}]`, recorder.Body.String())
}

func TestUploadRouteRejectsWrongField(t *testing.T) {
	t.Parallel()
	req := multipartRequest(t, "other", "one.txt")
	recorder := httptest.NewRecorder()
	log := logger.NewWriter(io.Discard)
	cfg := Config{MaxFiles: 2, MaxConcurrent: 1, MaxFileBytes: 8, MaxBodyBytes: 1024}
	Route(NewMockUsecase(t), httpout.NewResponder(log), log, cfg).Handler.ServeHTTP(recorder, req)
	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func multipartRequest(t *testing.T, field string, names ...string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, name := range names {
		part, err := writer.CreateFormFile(field, name)
		require.NoError(t, err)
		_, err = io.WriteString(part, name)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	req := httptest.NewRequest(http.MethodPost, "/api/v1/files", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}
