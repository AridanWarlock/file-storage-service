package httpmw

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/google/uuid"

	"filestorage/pkg/httpout"
	"filestorage/pkg/logger"
)

const RequestIDHeader = "X-Request-ID"

type Middleware struct {
	log     logger.Logger
	respond httpout.Responder
}

type responseWriter struct {
	http.ResponseWriter
	status    int
	committed bool
}

func New(log logger.Logger, respond httpout.Responder) Middleware {
	return Middleware{log: log, respond: respond}
}

func (m Middleware) Default(next http.Handler) http.Handler {
	return m.RequestID(m.AccessLog(m.Recover(next)))
}

func (m Middleware) RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(RequestIDHeader, uuid.NewString())
		next.ServeHTTP(w, r)
	})
}

func (m Middleware) AccessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		writer := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			m.log.Info().Str("request_id", w.Header().Get(RequestIDHeader)).
				Str("method", r.Method).Str("path", r.URL.Path).
				Int("status", writer.status).Dur("duration", time.Since(start)).Msg("HTTP request")
		}()
		next.ServeHTTP(writer, r)
	})
}

func (m Middleware) Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writer, ok := w.(*responseWriter)
		if !ok {
			writer = &responseWriter{ResponseWriter: w, status: http.StatusOK}
		}
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}
			if recovered == http.ErrAbortHandler {
				panic(recovered)
			}
			m.log.Error().Str("request_id", w.Header().Get(RequestIDHeader)).
				Str("method", r.Method).Str("path", r.URL.Path).
				Str("panic", fmt.Sprint(recovered)).Bytes("stack", debug.Stack()).Msg("panic serving HTTP request")
			if writer.committed {
				panic(http.ErrAbortHandler)
			}
			requestID := w.Header().Get(RequestIDHeader)
			clear(w.Header())
			if requestID != "" {
				w.Header().Set(RequestIDHeader, requestID)
			}
			m.respond.Problem(writer, r, http.StatusInternalServerError, "internal server error")
		}()
		next.ServeHTTP(writer, r)
	})
}

func (w *responseWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *responseWriter) WriteHeader(status int) {
	w.ResponseWriter.WriteHeader(status)
	if !w.committed {
		w.committed = status >= 200 || status == http.StatusSwitchingProtocols
		if w.committed {
			w.status = status
		}
	}
}

func (w *responseWriter) Write(data []byte) (int, error) {
	if !w.committed {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(data)
}

func (w *responseWriter) FlushError() error {
	if !w.committed {
		w.WriteHeader(http.StatusOK)
	}
	return http.NewResponseController(w.ResponseWriter).Flush()
}
