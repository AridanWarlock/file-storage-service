package upload

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"file-storage-service/pkg/errs"
	"file-storage-service/pkg/httpapi"
)

func TestUploadHandlerYieldsMultipartFiles(t *testing.T) {
	t.Parallel()
	respond := httpapi.NewResponder(slog.New(slog.DiscardHandler))
	usecase := NewMockUsecase(t)
	usecase.EXPECT().UploadFiles(mock.Anything, mock.Anything).
		Run(func(_ context.Context, input Input) {
			var names []string
			for file, err := range input.Files {
				require.NoError(t, err)
				full, err := io.ReadAll(file.Content)
				require.NoError(t, err)
				require.Equal(t, file.Name, string(full))
				names = append(names, file.Name)
			}
			require.Equal(t, []string{"one.txt", "two.txt"}, names)
		}).
		Return(Output{}, nil).Once()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, name := range []string{"one.txt", "two.txt"} {
		part, err := writer.CreateFormFile("files", name)
		require.NoError(t, err)
		_, err = io.WriteString(part, name)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())

	request := httptest.NewRequest(http.MethodPost, "/api/files", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	Handler(usecase, respond).ServeHTTP(response, request)
	require.Equal(t, http.StatusCreated, response.Code)
	require.JSONEq(t, "[]", response.Body.String())
}

func TestUploadHandlerRejectsWrongField(t *testing.T) {
	t.Parallel()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_, err := writer.CreateFormFile("other", "one.txt")
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	usecase := NewMockUsecase(t)
	usecase.EXPECT().UploadFiles(mock.Anything, mock.Anything).
		Run(func(_ context.Context, input Input) {
			for _, err := range input.Files {
				require.ErrorIs(t, err, errs.InvalidInput)
			}
		}).
		Return(Output{}, errs.InvalidInput).Once()

	request := httptest.NewRequest(http.MethodPost, "/api/files", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	respond := httpapi.NewResponder(slog.New(slog.DiscardHandler))
	Handler(usecase, respond).ServeHTTP(response, request)
	require.Equal(t, http.StatusBadRequest, response.Code)
}
