package telemetry

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestOTLPHTTPExporterSendsSpansOnShutdown(t *testing.T) {
	type request struct {
		method string
		path   string
		body   []byte
		err    error
	}
	received := make(chan request, 1)
	collector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		received <- request{method: r.Method, path: r.URL.Path, body: body, err: err}
		w.Header().Set("Content-Type", "application/x-protobuf")
		w.WriteHeader(http.StatusOK)
	}))
	defer collector.Close()
	endpoint := collector.URL + "/v1/traces"
	provider, err := New(t.Context(), Config{ServiceName: "test-service", TracesEndpoint: endpoint})
	require.NoError(t, err)

	_, span := provider.Tracer("test").Start(t.Context(), "work")
	require.NotEmpty(t, span.SpanContext().TraceID())
	span.End()
	require.NoError(t, provider.Shutdown(t.Context()))

	select {
	case req := <-received:
		require.NoError(t, req.err)
		require.Equal(t, http.MethodPost, req.method)
		require.Equal(t, "/v1/traces", req.path)
		require.NotEmpty(t, req.body)
	case <-time.After(time.Second):
		t.Fatal("collector did not receive the span")
	}
}
