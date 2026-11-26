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

	"filestorage/pkg/httpout"
	"filestorage/pkg/httpsrv"
	"filestorage/pkg/logger"
)

func TestUploadRouteAcceptsMultipartFiles(t *testing.T) {
	t.Parallel()
	usecase := NewMockUsecase(t)
	usecase.EXPECT().UploadFiles(mock.Anything, mock.Anything).
		Run(func(_ context.Context, input Input) {
			require.Len(t, input.Files, 2)
			for i, name := range []string{"one.txt", "two.txt"} {
				require.Equal(t, name, input.Files[i].Name)
				content, err := io.ReadAll(input.Files[i].Content)
				require.NoError(t, err)
				require.Equal(t, name, string(content))
			}
		}).Return(Output{}, nil).Once()
	req := multipartRequest(t, "files", "one.txt", "two.txt")
	recorder := httptest.NewRecorder()
	route := Route(usecase, httpout.NewResponder(logger.NewWriter(io.Discard)))

	httpsrv.NewMux(route).ServeHTTP(recorder, req)

	require.Equal(t, http.StatusAccepted, recorder.Code)
	require.JSONEq(t, "[]", recorder.Body.String())
}

func TestUploadRouteRejectsWrongField(t *testing.T) {
	t.Parallel()
	req := multipartRequest(t, "other", "one.txt")
	recorder := httptest.NewRecorder()
	route := Route(NewMockUsecase(t), httpout.NewResponder(logger.NewWriter(io.Discard)))

	route.Handler.ServeHTTP(recorder, req)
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
