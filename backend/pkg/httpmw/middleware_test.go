package httpmw

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"filestorage/pkg/httpout"
	"filestorage/pkg/logger"
)

func TestRecoverRespondsBeforeHeadersAreCommitted(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	log := logger.NewWriter(&logs)
	handler := Chain(Trace(sdktrace.NewTracerProvider()), RequestID(), AccessLog(log), Recover(log, httpout.NewResponder(log)))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", "attachment")
		panic("internal diagnostic")
	}))
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/files", nil))

	require.Equal(t, http.StatusInternalServerError, recorder.Code)
	require.Empty(t, recorder.Header().Get("Content-Disposition"))
	require.JSONEq(t, `{"error":"internal server error"}`, recorder.Body.String())
	require.Contains(t, logs.String(), "internal diagnostic")
	require.Contains(t, logs.String(), `"stack":`)
	requestID := recorder.Header().Get(RequestIDHeader)
	require.NotEmpty(t, requestID)
	require.Contains(t, logs.String(), requestID)
	require.Len(t, recorder.Header().Get(TraceIDHeader), 32)
	require.Contains(t, logs.String(), `"status":500`)
}

func TestRecoverAbortsCommittedResponse(t *testing.T) {
	t.Parallel()
	log := logger.NewWriter(io.Discard)
	handler := Chain(Trace(sdktrace.NewTracerProvider()), RequestID(), AccessLog(log), Recover(log, httpout.NewResponder(log)))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte("file bytes"))
		require.NoError(t, err)
		panic("error after write")
	}))
	recorder := httptest.NewRecorder()

	require.PanicsWithValue(t, http.ErrAbortHandler, func() {
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/files/1/download", nil))
	})
	require.Equal(t, "file bytes", recorder.Body.String())
}
