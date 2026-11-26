package httpout

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"filestorage/pkg/errs"
	"filestorage/pkg/logger"
)

func TestUnavailableKeepsCauseOutOfResponse(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	respond := NewResponder(logger.NewWriter(&logs))
	req := httptest.NewRequest(http.MethodPost, "/api/files", nil)
	recorder := httptest.NewRecorder()
	err := fmt.Errorf("disk refused removal: %w", errs.Unavailable)

	respond.Error(recorder, req, err)

	require.Equal(t, http.StatusServiceUnavailable, recorder.Code)
	require.JSONEq(t, `{"error":"service unavailable"}`, recorder.Body.String())
	require.Contains(t, logs.String(), "disk refused removal")
}
