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

func TestDeleteRouteReturnsOneJSONResultPerID(t *testing.T) {
	t.Parallel()
	usecase := NewMockUsecase(t)
	usecase.EXPECT().DeleteFiles(mock.Anything, Input{IDs: []int64{2, 9}}).
		Return([]Result{{ID: 2}, {ID: 9, Err: errs.NotFound}}, nil).Once()
	log := logger.NewWriter(io.Discard)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/files", strings.NewReader("[2,9]"))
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
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/files", strings.NewReader(body))
		recorder := httptest.NewRecorder()

		Route(u, httpout.NewResponder(log)).Handler.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusBadRequest, recorder.Code, body)
	}
}

func TestDeleteRouteRejectsQueryIDs(t *testing.T) {
	t.Parallel()
	log := logger.NewWriter(io.Discard)
	route := Route(NewMockUsecase(t), httpout.NewResponder(log))
	for _, body := range []string{"", "[2]"} {
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/files?ids=2", strings.NewReader(body))
		recorder := httptest.NewRecorder()

		route.Handler.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusBadRequest, recorder.Code)
	}
}
