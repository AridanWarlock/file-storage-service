package httpin

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"file-storage-service/pkg/errs"
)

func TestDecodeJSON(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name        string
		body        string
		limit       int64
		wantInvalid bool
		wantLimit   bool
	}{
		{name: "valid document at limit", body: `{"id":7}`, limit: 8},
		{name: "empty body", body: "", limit: 8, wantInvalid: true},
		{name: "malformed", body: `{"id"`, limit: 8, wantInvalid: true},
		{name: "unknown field", body: `{"x":7}`, limit: 8, wantInvalid: true},
		{name: "extra document", body: `{"id":7} {}`, limit: 20, wantInvalid: true},
		{name: "oversized tail", body: `{"id":7}  `, limit: 8, wantInvalid: true, wantLimit: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			var dst struct {
				ID int64 `json:"id"`
			}
			err := DecodeJSON(httptest.NewRecorder(), req, tc.limit, &dst)
			if !tc.wantInvalid {
				require.NoError(t, err)
				require.EqualValues(t, 7, dst.ID)
				return
			}
			require.ErrorIs(t, err, errs.InvalidInput)
			var maxBytes *http.MaxBytesError
			require.Equal(t, tc.wantLimit, errors.As(err, &maxBytes), "body limit cause")
		})
	}
}
