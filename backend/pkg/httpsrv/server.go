package httpsrv

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"filestorage/pkg/httpmw"
	"filestorage/pkg/lifecycle"
	"filestorage/pkg/logger"
)

type Config struct {
	Address         string        `env:"HTTP_ADDRESS,notEmpty" envDefault:":8080"`
	ReadTimeout     time.Duration `env:"HTTP_READ_TIMEOUT" envDefault:"1m"`
	WriteTimeout    time.Duration `env:"HTTP_WRITE_TIMEOUT" envDefault:"2m"`
	ShutdownTimeout time.Duration `env:"HTTP_SHUTDOWN_TIMEOUT" envDefault:"10s"`
}

type Route struct {
	Method  string
	Version string
	Path    string
	Handler http.HandlerFunc
}

type Server struct {
	server  *http.Server
	timeout time.Duration
	log     logger.Logger
}

type errorWriter struct{ log logger.Logger }

func New(cfg Config, mw httpmw.Middleware, logSink logger.Logger, routes ...Route) *Server {
	return &Server{
		server: &http.Server{
			Addr:              cfg.Address,
			Handler:           mw.Default(NewMux(routes...)),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       cfg.ReadTimeout,
			WriteTimeout:      cfg.WriteTimeout,
			IdleTimeout:       time.Minute,
			MaxHeaderBytes:    32 << 10, // 32 KiB
			ErrorLog:          log.New(errorWriter{logSink}, "", 0),
		},
		timeout: cfg.ShutdownTimeout,
		log:     logSink,
	}
}

func NewMux(routes ...Route) *http.ServeMux {
	mux := http.NewServeMux()
	for _, route := range routes {
		mux.HandleFunc(route.Method+" /api/"+route.Version+route.Path, route.Handler)
	}
	return mux
}

func (s *Server) Run(ctx context.Context) error {
	s.log.Info().Str("address", s.server.Addr).Msg("starting HTTP server")
	return lifecycle.ServeHTTP(ctx, s.server, s.timeout)
}

func (w errorWriter) Write(p []byte) (int, error) {
	w.log.Error().Msg(strings.TrimSuffix(string(p), "\n"))
	return len(p), nil
}
