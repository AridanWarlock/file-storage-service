package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	adapter "file-storage-service/internal/adapter/postgres"
	"file-storage-service/internal/config"
	"file-storage-service/internal/usecases/v1/files/download"
	"file-storage-service/internal/usecases/v1/files/list"
	"file-storage-service/internal/usecases/v1/files/remove"
	"file-storage-service/internal/usecases/v1/files/upload"
	"file-storage-service/pkg/fileservice"
	"file-storage-service/pkg/httpapi"
	"file-storage-service/pkg/lifecycle"
	"file-storage-service/pkg/postgres"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(logger); err != nil {
		logger.Error("file storage stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) (err error) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg := config.Load()

	db, err := postgres.New(ctx, cfg.DatabaseURL, 5*time.Second)
	if err != nil {
		return err
	}
	defer db.Close()

	storage, err := fileservice.New(cfg.UploadsDir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, storage.Close()) }()

	repository := adapter.New(db)
	respond := httpapi.NewResponder(logger)
	mux := http.NewServeMux()
	mux.Handle("GET /api/files", list.Handler(list.New(repository), respond))
	mux.Handle("POST /api/files", upload.Handler(upload.New(repository, storage), respond))
	mux.Handle("GET /api/files/{id}/download", download.Handler(download.New(repository, storage), respond, logger))
	mux.Handle("DELETE /api/files", remove.Handler(remove.New(repository, storage), respond, logger))

	server := &http.Server{
		Addr:              cfg.HTTPAddress,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       time.Minute,
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    32 << 10,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}
	logger.Info("starting file storage", "address", server.Addr)
	if err := lifecycle.ServeHTTP(ctx, server, 10*time.Second); err != nil {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	return nil
}
