package remove

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"filestorage/internal/domain"
	"filestorage/pkg/httpout"
	"filestorage/pkg/httpsrv"
	"filestorage/pkg/logger"
)

func TestDeleteRouteReturnsNoContent(t *testing.T) {
	t.Parallel()
	usecase := NewMockUsecase(t)
	usecase.EXPECT().DeleteFiles(mock.Anything, Input{IDs: []domain.FileID{2, 9}}).Return(nil).Once()
	log := logger.NewWriter(io.Discard)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/files?ids=2,9", nil)
	recorder := httptest.NewRecorder()

	httpsrv.NewMux(Route(usecase, httpout.NewResponder(log))).ServeHTTP(recorder, req)

	require.Equal(t, http.StatusNoContent, recorder.Code)
	require.Empty(t, recorder.Body.String())
}

func TestDeleteRouteRejectsMalformedRequests(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, query, body string
	}{
		{name: "no IDs"},
		{name: "invalid ID", query: "?ids=invalid"},
		{name: "repeated field", query: "?ids=1&ids=2"},
		{name: "body", query: "?ids=1", body: "[1]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			log := logger.NewWriter(io.Discard)
			route := Route(NewMockUsecase(t), httpout.NewResponder(log))
			req := httptest.NewRequest(http.MethodDelete, "/api/v1/files"+tc.query, strings.NewReader(tc.body))
			recorder := httptest.NewRecorder()
			route.Handler.ServeHTTP(recorder, req)
			require.Equal(t, http.StatusBadRequest, recorder.Code)
		})
	}
}
