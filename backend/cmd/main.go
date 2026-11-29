package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"filestorage/internal/adapter/postgres"
	"filestorage/internal/config"
	"filestorage/internal/files/v1/jobs/maintenance"
	"filestorage/internal/files/v1/usecases/download"
	"filestorage/internal/files/v1/usecases/list"
	"filestorage/internal/files/v1/usecases/recoverupload"
	"filestorage/internal/files/v1/usecases/remove"
	"filestorage/internal/files/v1/usecases/removecontent"
	"filestorage/internal/files/v1/usecases/upload"
	"filestorage/pkg/filestorage"
	"filestorage/pkg/httpmw"
	"filestorage/pkg/httpout"
	"filestorage/pkg/httpsrv"
	"filestorage/pkg/lifecycle"
	"filestorage/pkg/logger"
	"filestorage/pkg/telemetry"
)

func main() {
	cfg := config.MustLoad()
	log, err := logger.New(cfg.Logger)
	if err != nil {
		panic(fmt.Errorf("initialize logger: %w", err))
	}
	if err := run(cfg, log); err != nil {
		log.Error().Err(err).Msg("file storage stopped")
		os.Exit(1)
	}
}

func run(cfg config.Config, log logger.Logger) (err error) {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	traces, err := telemetry.New(ctx, cfg.Telemetry)
	if err != nil {
		return fmt.Errorf("initialize tracing: %w", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err = errors.Join(err, traces.Shutdown(ctx))
	}()

	repository, err := postgres.New(ctx, cfg.Postgres, traces)
	if err != nil {
		return fmt.Errorf("initialize metadata repository: %w", err)
	}
	defer repository.Close()

	storage, err := filestorage.New(cfg.Storage)
	if err != nil {
		return fmt.Errorf("initialize file storage: %w", err)
	}
	defer func() {
		if closeErr := storage.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close file storage: %w", closeErr))
		}
	}()

	respond := httpout.NewResponder(log)
	middleware := httpmw.Chain(
		httpmw.Trace(traces),
		httpmw.RequestID(),
		httpmw.AccessLog(log),
		httpmw.Recover(log, respond),
	)
	server := httpsrv.NewServer(cfg.HTTP, middleware, log)
	removeContent := removecontent.New(repository, storage)

	if err := server.RegisterRoutes(
		list.Route(list.New(repository), respond),
		upload.Route(upload.New(repository, storage, cfg.Upload), respond, log, cfg.Upload),
		download.Route(download.New(repository, storage), respond, log),
		download.ArchiveRoute(download.NewArchive(repository, storage), respond, log),
		remove.Route(remove.New(repository), respond),
	); err != nil {
		return fmt.Errorf("register HTTP routes: %w", err)
	}

	recoverUpload := recoverupload.New(repository, storage)
	worker := maintenance.NewWorker(repository, recoverUpload, removeContent, log)
	return lifecycle.Run(ctx, server.Run, worker.Run)
}
