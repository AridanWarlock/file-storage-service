package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"file-storage-service/internal/adapter/postgres"
	"file-storage-service/internal/config"
	"file-storage-service/internal/usecases/v1/files/download"
	"file-storage-service/internal/usecases/v1/files/list"
	"file-storage-service/internal/usecases/v1/files/remove"
	"file-storage-service/internal/usecases/v1/files/upload"
	"file-storage-service/pkg/fileservice"
	"file-storage-service/pkg/httpout"
	"file-storage-service/pkg/httpsrv"
	"file-storage-service/pkg/lifecycle"
	"file-storage-service/pkg/logger"
)

func main() {
	log := logger.New(os.Stderr)
	if err := run(log); err != nil {
		log.Error("file storage stopped", err, nil)
		os.Exit(1)
	}
}

func run(log *logger.Logger) (err error) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg := config.Load()

	repository, err := postgres.New(ctx, postgres.Config{
		DSN:     cfg.DatabaseURL,
		Timeout: 5 * time.Second,
	})
	if err != nil {
		return err
	}
	defer repository.Close()

	storage, err := fileservice.New(cfg.UploadsDir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, storage.Close()) }()

	respond := httpout.NewResponder(log)
	mux := httpsrv.NewMux(
		list.Route(list.New(repository), respond),
		upload.Route(upload.New(repository, storage), respond),
		download.Route(download.New(repository, storage), respond, log),
		remove.Route(remove.New(repository, storage), respond, log),
	)

	server := &http.Server{
		Addr:              cfg.HTTPAddress,
		Handler:           httpsrv.Recover(mux, respond, log),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       time.Minute,
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    32 << 10,
		ErrorLog:          log.StdlibErrorLogger(),
	}
	log.Info("starting file storage", map[string]any{"address": server.Addr})
	if err := lifecycle.ServeHTTP(ctx, server, 10*time.Second); err != nil {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	return nil
}
