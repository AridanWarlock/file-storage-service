package download

import (
	"log/slog"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/errs"
	"file-storage-service/pkg/httpapi"
)

func TestDownloadHandlerStreamsAttachmentAndClosesReader(t *testing.T) {
	t.Parallel()
	logger := slog.New(slog.DiscardHandler)
	respond := httpapi.NewResponder(logger)
	usecase := NewMockUsecase(t)
	file, err := domain.NewFile(1, domain.AttributesInput{
		OriginalName: "отчёт.txt",
		StoredName:   "00000000000000000000000000000001",
		Size:         4,
		MIMEType:     "text/plain",
		UploadedAt:   time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC),
	})
	require.NoError(t, err)
	content := &recordingReader{Reader: strings.NewReader("data")}
	usecase.EXPECT().DownloadFile(mock.Anything, Input{ID: 1}).
		Return(Output{File: file, Content: content}, nil).Once()

	request := httptest.NewRequest(http.MethodGet, "/api/files/1/download", nil)
	request.SetPathValue("id", "1")
	response := httptest.NewRecorder()
	Handler(usecase, respond, logger).ServeHTTP(response, request)

	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "data", response.Body.String())
	require.Equal(t, "text/plain", response.Header().Get("Content-Type"))
	kind, params, err := mime.ParseMediaType(response.Header().Get("Content-Disposition"))
	require.NoError(t, err)
	require.Equal(t, "attachment", kind)
	require.Equal(t, "отчёт.txt", params["filename"])
	require.True(t, content.closed)
}

func TestDownloadHandlerReturnsNotFound(t *testing.T) {
	t.Parallel()
	logger := slog.New(slog.DiscardHandler)
	respond := httpapi.NewResponder(logger)
	usecase := NewMockUsecase(t)
	usecase.EXPECT().DownloadFile(mock.Anything, Input{ID: 1}).
		Return(Output{}, errs.NotFound).Once()

	request := httptest.NewRequest(http.MethodGet, "/api/files/1/download", nil)
	request.SetPathValue("id", "1")
	response := httptest.NewRecorder()
	Handler(usecase, respond, logger).ServeHTTP(response, request)
	require.Equal(t, http.StatusNotFound, response.Code)
}

type recordingReader struct {
	*strings.Reader
	closed bool
}

func (r *recordingReader) Close() error {
	r.closed = true
	return nil
}
