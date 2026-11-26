package httpsrv

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"file-storage-service/pkg/httpout"
)

func Recover(next http.Handler, respond *httpout.Responder, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writer := &responseWriter{ResponseWriter: w}
		defer func() {
			if recovered := recover(); recovered != nil {
				if recovered == http.ErrAbortHandler {
					panic(recovered)
				}
				logger.ErrorContext(r.Context(), "panic serving HTTP request",
					"method", r.Method,
					"path", r.URL.Path,
					"panic", recovered,
					"stack", string(debug.Stack()),
				)
				if writer.committed {
					panic(http.ErrAbortHandler)
				}
				clear(w.Header())
				respond.Problem(w, r, http.StatusInternalServerError, "internal server error")
			}
		}()
		next.ServeHTTP(writer, r)
	})
}

type responseWriter struct {
	http.ResponseWriter
	committed bool
}

func (w *responseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *responseWriter) WriteHeader(status int) {
	w.ResponseWriter.WriteHeader(status)
	if status >= 200 || status == http.StatusSwitchingProtocols {
		w.committed = true
	}
}

func (w *responseWriter) Write(data []byte) (int, error) {
	w.committed = true
	return w.ResponseWriter.Write(data)
}
