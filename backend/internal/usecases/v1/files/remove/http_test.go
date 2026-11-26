package remove

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/errs"
	"file-storage-service/pkg/httpout"
	"file-storage-service/pkg/httpsrv"
)

func TestDeleteRouteMapsRequestAndPartialResult(t *testing.T) {
	t.Parallel()
	usecase := NewMockUsecase(t)
	usecase.EXPECT().DeleteFiles(mock.Anything, Input{IDs: []domain.FileID{2, 9}}).
		Return(Output{
			DeletedIDs: []domain.FileID{2},
			Failures:   []Failure{{ID: 9, Cause: errs.NotFound}},
		}, nil).Once()
	logger := slog.New(slog.DiscardHandler)
	req := httptest.NewRequest(http.MethodDelete, "/api/files", strings.NewReader("[2,9]"))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	recorder := httptest.NewRecorder()

	httpsrv.NewMux(Route(usecase, httpout.NewResponder(logger), logger)).ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.JSONEq(t, `{"deletedIds":[2],"errors":[{"id":9,"code":"not_found"}]}`, recorder.Body.String())
}

func TestDeleteRouteRejectsInvalidBodiesBeforeUsecase(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		body   string
		status int
	}{
		{name: "null", body: "null", status: http.StatusBadRequest},
		{name: "invalid type", body: "[true]", status: http.StatusBadRequest},
		{name: "two arrays", body: "[1] [2]", status: http.StatusBadRequest},
		{name: "oversized tail", body: "[1]" + strings.Repeat(" ", maxDeleteBodyBytes), status: http.StatusRequestEntityTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			logger := slog.New(slog.DiscardHandler)
			route := Route(NewMockUsecase(t), httpout.NewResponder(logger), logger)
			req := httptest.NewRequest(http.MethodDelete, "/api/files", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()

			route.Handler.ServeHTTP(recorder, req)

			require.Equal(t, tc.status, recorder.Code)
		})
	}
}
