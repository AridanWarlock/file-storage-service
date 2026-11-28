package httpsrv

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"filestorage/pkg/httpmw"
	"filestorage/pkg/logger"
	"filestorage/pkg/validate"
)

var versionPattern = regexp.MustCompile(`^v[1-9][0-9]*$`)

type Config struct {
	Address         string        `env:"HTTP_ADDRESS" envDefault:":8080" validate:"required"`
	ReadTimeout     time.Duration `env:"HTTP_READ_TIMEOUT" envDefault:"15m" validate:"gt=0"`
	WriteTimeout    time.Duration `env:"HTTP_WRITE_TIMEOUT" envDefault:"20m" validate:"gt=0"`
	ShutdownTimeout time.Duration `env:"HTTP_SHUTDOWN_TIMEOUT" envDefault:"10s" validate:"gt=0"`
}

type Route struct {
	Method  string
	Version string
	Path    string
	Handler http.HandlerFunc
}

type Server struct {
	server  *http.Server
	mux     *http.ServeMux
	timeout time.Duration
	log     logger.Logger
}

type errorWriter struct{ log logger.Logger }

func (c Config) Validate() error {
	if err := validate.Check(validate.V.Struct(c)); err != nil {
		return fmt.Errorf("HTTP configuration: %w", err)
	}
	if _, _, err := net.SplitHostPort(c.Address); err != nil {
		return fmt.Errorf("HTTP address: %w", err)
	}
	return nil
}

func (r Route) Validate() error {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
		http.MethodPatch, http.MethodDelete, http.MethodOptions:
	default:
		return fmt.Errorf("invalid HTTP method %q", r.Method)
	}
	if !versionPattern.MatchString(r.Version) {
		return fmt.Errorf("invalid API version %q", r.Version)
	}
	if !strings.HasPrefix(r.Path, "/") || strings.ContainsAny(r.Path, " ?#\r\n\t") {
		return fmt.Errorf("invalid API path %q", r.Path)
	}
	if r.Handler == nil {
		return errors.New("route handler is required")
	}
	return nil
}

func NewServer(cfg Config, middleware httpmw.Middleware, logSink logger.Logger) *Server {
	mux := http.NewServeMux()
	return &Server{
		server: &http.Server{
			Addr:              cfg.Address,
			Handler:           middleware.Default(mux),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       cfg.ReadTimeout,
			WriteTimeout:      cfg.WriteTimeout,
			IdleTimeout:       time.Minute,
			MaxHeaderBytes:    32 << 10, // 32 KiB
			ErrorLog:          log.New(errorWriter{logSink}, "", 0),
		},
		mux:     mux,
		timeout: cfg.ShutdownTimeout,
		log:     logSink,
	}
}

func (s *Server) RegisterRoutes(routes ...Route) error {
	for _, route := range routes {
		if err := route.Validate(); err != nil {
			return err
		}
	}
	for _, route := range routes {
		s.mux.HandleFunc(route.Method+" /api/"+route.Version+route.Path, route.Handler)
	}
	return nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.server.Handler.ServeHTTP(w, r)
}

func (s *Server) Run(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.server.Addr)
	if err != nil {
		return fmt.Errorf("listen for HTTP: %w", err)
	}
	requestCtx, cancelRequests := context.WithCancel(context.WithoutCancel(ctx))
	defer cancelRequests()
	s.server.BaseContext = func(net.Listener) context.Context { return requestCtx }

	s.log.Info().Str("address", listener.Addr().String()).Msg("starting HTTP server")
	served := make(chan error, 1)
	go func() {
		err := s.server.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		served <- err
	}()

	select {
	case err := <-served:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.timeout)
		defer cancel()
		err := s.server.Shutdown(shutdownCtx)
		if err != nil {
			cancelRequests()
			err = errors.Join(err, s.server.Close())
		}
		return errors.Join(err, <-served)
	}
}

func (w errorWriter) Write(p []byte) (int, error) {
	w.log.Error().Msg(strings.TrimSuffix(string(p), "\n"))
	return len(p), nil
}
