package upload

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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
		{ID: 1, Name: "one.txt", State: domain.FileLoaded},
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
	for _, tc := range []struct {
		name   string
		files  []testFile
		detail string
	}{
		{name: "empty file", files: []testFile{{"empty.txt", ""}}, detail: "Файл 2 (empty.txt) пуст."},
		{name: "oversized file", files: []testFile{{"large.txt", strings.Repeat("a", 1025)}}, detail: "не более 1 КиБ"},
		{name: "too many files", files: []testFile{{"two.txt", "two"}, {"three.txt", "three"}}, detail: "до 2 файлов"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := Config{MaxFiles: 2, MaxFileBytes: 1 << 10, MaxBodyBytes: 4 << 10}
			files := append([]testFile{{"ok.txt", "ok"}}, tc.files...)
			req := multipartRequest(t, "files", files...)
			recorder := httptest.NewRecorder()
			log := logger.NewWriter(io.Discard)

			Route(NewMockUsecase(t), httpout.NewResponder(log), log, cfg).Handler.ServeHTTP(recorder, req)

			require.Equal(t, http.StatusBadRequest, recorder.Code)
			require.Contains(t, recorder.Body.String(), `"error":"invalid request"`)
			require.Contains(t, recorder.Body.String(), tc.detail)
		})
	}
}

func TestUploadRouteRejectsOversizedBody(t *testing.T) {
	t.Parallel()
	cfg := Config{MaxFiles: 2, MaxFileBytes: 256 << 20, MaxBodyBytes: 1 << 30}
	req := multipartRequest(t, "files", testFile{"ok.txt", "ok"})
	req.ContentLength = cfg.MaxBodyBytes + 1
	recorder := httptest.NewRecorder()
	log := logger.NewWriter(io.Discard)

	Route(NewMockUsecase(t), httpout.NewResponder(log), log, cfg).Handler.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusRequestEntityTooLarge, recorder.Code)
	require.Contains(t, recorder.Body.String(), "не более 1 ГиБ")
}

func TestUploadRouteReportsInvalidFileFromUsecase(t *testing.T) {
	t.Parallel()
	log := logger.NewWriter(io.Discard)
	cfg := Config{MaxFiles: 2, MaxFileBytes: 8, MaxBodyBytes: 1024}
	req := multipartRequest(t, "files", testFile{"one.txt", "ok"}, testFile{"..", "bad"})
	recorder := httptest.NewRecorder()
	usecase := New(NewMockPostgres(t), NewMockStorage(t))

	Route(usecase, httpout.NewResponder(log), log, cfg).Handler.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusBadRequest, recorder.Code)
	require.Contains(t, recorder.Body.String(), "Не удалось принять файл 2 (..)")
}

func TestUploadStopsReadingOversizedRequest(t *testing.T) {
	t.Parallel()
	const limit = 1 << 10
	part := "--test\r\nContent-Disposition: form-data; name=\"files\"; filename=\"test.txt\"\r\n\r\n"
	chunk := part + strings.Repeat("a", limit+1-len(part))

	for _, tc := range []struct {
		name    string
		payload string
	}{
		{name: "content length", payload: "Content-Length: 1025\r\n\r\n"},
		{name: "chunked", payload: fmt.Sprintf("Transfer-Encoding: chunked\r\n\r\n%x\r\n%s\r\n", len(chunk), chunk)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			log := logger.NewWriter(io.Discard)
			cfg := Config{MaxFiles: 2, MaxFileBytes: limit, MaxBodyBytes: limit}
			route := Route(NewMockUsecase(t), httpout.NewResponder(log), log, cfg)
			server := httptest.NewServer(route.Handler)
			defer server.Close()

			conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", server.Listener.Addr().String())
			require.NoError(t, err)
			defer func() { require.NoError(t, conn.Close()) }()
			require.NoError(t, conn.SetDeadline(time.Now().Add(3*time.Second)))
			_, err = io.WriteString(conn, "POST /api/v1/files HTTP/1.1\r\nHost: localhost\r\nContent-Type: multipart/form-data; boundary=test\r\n"+tc.payload)
			require.NoError(t, err)

			response, err := http.ReadResponse(bufio.NewReader(conn), nil)
			require.NoError(t, err)
			defer func() { require.NoError(t, response.Body.Close()) }()
			body, err := io.ReadAll(response.Body)
			require.NoError(t, err)
			require.Equal(t, http.StatusRequestEntityTooLarge, response.StatusCode)
			require.True(t, response.Close)
			require.Contains(t, string(body), "не более 1 КиБ")
		})
	}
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
	req := httptest.NewRequest(http.MethodPost, "/api/v1/files", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}
