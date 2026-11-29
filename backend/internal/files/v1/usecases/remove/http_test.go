package remove

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"filestorage/pkg/httpout"
	"filestorage/pkg/logger"
)

func TestDeleteRouteReturnsOneJSONResultPerID(t *testing.T) {
	t.Parallel()
	usecase := NewMockUsecase(t)
	usecase.EXPECT().DeleteFiles(mock.Anything, Input{IDs: []int64{2, 9}}).
		Return([]int64{2}, nil).Once()
	log := logger.NewWriter(io.Discard)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/files", strings.NewReader(`{"ids":[2,9]}`))
	recorder := httptest.NewRecorder()

	Route(usecase, httpout.NewResponder(log)).Handler.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.JSONEq(t, `[{"id":2,"deleted":true},{"id":9,"deleted":false,"error":"not_found"}]`, recorder.Body.String())
}

func TestDeleteRouteRejectsMalformedJSON(t *testing.T) {
	t.Parallel()
	for _, body := range []string{"", `{"ids":[1]`, `{"ids":[1]} {}`, "[1]", `{"ids":[1,0]}`, `{"ids":[1],"unknown":true}`, "null", `{"ids":[]}`} {
		log := logger.NewWriter(io.Discard)
		u := New(NewMockPostgres(t))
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
	for _, body := range []string{"", `{"ids":[2]}`} {
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/files?ids=2", strings.NewReader(body))
		recorder := httptest.NewRecorder()

		route.Handler.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusBadRequest, recorder.Code)
	}
}

func TestDeleteRouteRejectsOversizedJSON(t *testing.T) {
	t.Parallel()
	log := logger.NewWriter(io.Discard)
	body := strings.NewReader(`{"ids":[1]}` + strings.Repeat(" ", 4096))
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/files", body)
	recorder := httptest.NewRecorder()

	Route(NewMockUsecase(t), httpout.NewResponder(log)).Handler.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusRequestEntityTooLarge, recorder.Code)
}
