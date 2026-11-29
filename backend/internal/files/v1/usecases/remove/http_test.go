package remove

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"filestorage/pkg/errs"
	"filestorage/pkg/httpout"
	"filestorage/pkg/logger"
)

func TestVersionedDeleteRouteReturnsNoContent(t *testing.T) {
	t.Parallel()
	usecase := NewMockUsecase(t)
	usecase.EXPECT().ScheduleDeletion(mock.Anything, Input{IDs: []int64{2, 9}}).Return(nil).Once()
	log := logger.NewWriter(io.Discard)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/files?ids=2,9", nil)
	recorder := httptest.NewRecorder()

	VersionedRoute(usecase, httpout.NewResponder(log)).Handler.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusNoContent, recorder.Code)
	require.Empty(t, recorder.Body.String())
}

func TestVersionedDeleteRouteRejectsMalformedRequests(t *testing.T) {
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
			route := VersionedRoute(NewMockUsecase(t), httpout.NewResponder(log))
			req := httptest.NewRequest(http.MethodDelete, "/api/v1/files"+tc.query, strings.NewReader(tc.body))
			recorder := httptest.NewRecorder()
			route.Handler.ServeHTTP(recorder, req)
			require.Equal(t, http.StatusBadRequest, recorder.Code)
		})
	}
}

func TestDeleteRouteReturnsOneJSONResultPerID(t *testing.T) {
	t.Parallel()
	usecase := NewMockUsecase(t)
	usecase.EXPECT().DeleteFiles(mock.Anything, Input{IDs: []int64{2, 9}}).
		Return([]Result{{ID: 2}, {ID: 9, Err: errs.NotFound}}, nil).Once()
	log := logger.NewWriter(io.Discard)
	req := httptest.NewRequest(http.MethodDelete, "/api/files", strings.NewReader("[2,9]"))
	recorder := httptest.NewRecorder()

	Route(usecase, httpout.NewResponder(log)).Handler.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.JSONEq(t, `[{"id":2,"deleted":true},{"id":9,"deleted":false,"error":"not_found"}]`, recorder.Body.String())
}

func TestDeleteRouteRejectsMalformedJSON(t *testing.T) {
	t.Parallel()
	for _, body := range []string{"", "[1", "[1] []", `{"ids":[1]}`, "[1,0]", "null", "[]"} {
		log := logger.NewWriter(io.Discard)
		u := New(NewMockPostgres(t), NewMockContentRemover(t))
		req := httptest.NewRequest(http.MethodDelete, "/api/files", strings.NewReader(body))
		recorder := httptest.NewRecorder()

		Route(u, httpout.NewResponder(log)).Handler.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusBadRequest, recorder.Code, body)
	}
}
