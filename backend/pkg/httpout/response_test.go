package httpout

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"file-storage-service/pkg/errs"
)

func TestCleanupFailureOverridesRequestError(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	respond := NewResponder(slog.New(slog.NewTextHandler(&logs, nil)))
	req := httptest.NewRequest(http.MethodPost, "/api/files", nil)
	recorder := httptest.NewRecorder()
	err := errors.Join(errs.TooLarge, fmt.Errorf("%w: disk refused removal", errs.CleanupFailed))

	respond.Error(recorder, req, err)

	require.Equal(t, http.StatusInternalServerError, recorder.Code)
	require.JSONEq(t, `{"error":"internal server error"}`, recorder.Body.String())
	require.Contains(t, logs.String(), "disk refused removal")
}
