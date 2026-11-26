package httpsrv

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"file-storage-service/pkg/httpout"
	"file-storage-service/pkg/logger"
)

func TestRecoverRespondsBeforeHeadersAreCommitted(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	log := logger.New(&logs)
	handler := Recover(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", "attachment")
		panic("internal diagnostic")
	}), httpout.NewResponder(log), log)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/files", nil))

	require.Equal(t, http.StatusInternalServerError, recorder.Code)
	require.Empty(t, recorder.Header().Get("Content-Disposition"))
	require.JSONEq(t, `{"error":"internal server error"}`, recorder.Body.String())
	require.Contains(t, logs.String(), "internal diagnostic")
	require.Contains(t, logs.String(), `"stack":`)
}

func TestRecoverAbortsCommittedResponse(t *testing.T) {
	t.Parallel()
	log := logger.New(io.Discard)
	handler := Recover(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte("file bytes"))
		require.NoError(t, err)
		panic("error after write")
	}), httpout.NewResponder(log), log)
	recorder := httptest.NewRecorder()

	require.PanicsWithValue(t, http.ErrAbortHandler, func() {
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/files/1/download", nil))
	})
	require.Equal(t, "file bytes", recorder.Body.String())
}
