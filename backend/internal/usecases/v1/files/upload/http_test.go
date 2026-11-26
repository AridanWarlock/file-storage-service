package upload

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"file-storage-service/pkg/errs"
	"file-storage-service/pkg/httpin"
	"file-storage-service/pkg/httpout"
	"file-storage-service/pkg/logger"
)

func TestUploadHandlerYieldsMultipartFiles(t *testing.T) {
	t.Parallel()
	respond := httpout.NewResponder(logger.New(io.Discard))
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
	Route(usecase, respond).Handler.ServeHTTP(response, request)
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
	respond := httpout.NewResponder(logger.New(io.Discard))
	Route(usecase, respond).Handler.ServeHTTP(response, request)
	require.Equal(t, http.StatusBadRequest, response.Code)
}

func TestMultipartLimitIncludesEpilogue(t *testing.T) {
	t.Parallel()
	var content bytes.Buffer
	writer := multipart.NewWriter(&content)
	part, err := writer.CreateFormFile("files", "one.txt")
	require.NoError(t, err)
	_, err = io.WriteString(part, "one")
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	limit := int64(content.Len() + 128)
	_, err = content.WriteString(strings.Repeat("x", 8192))
	require.NoError(t, err)
	request := httptest.NewRequest(http.MethodPost, "/api/files", &content)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	httpin.LimitBody(httptest.NewRecorder(), request, limit)
	reader, err := request.MultipartReader()
	require.NoError(t, err)

	files := 0
	var readErr error
	for file, err := range multipartFiles(reader, request.Body) {
		if err != nil {
			readErr = err
			break
		}
		_, err := io.Copy(io.Discard, file.Content)
		require.NoError(t, err)
		files++
	}
	require.Equal(t, 1, files)
	var maxBytes *http.MaxBytesError
	require.ErrorAs(t, readErr, &maxBytes)
	require.Equal(t, limit, maxBytes.Limit)
}
