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
	"filestorage/internal/usecases/v1/files/download"
	"filestorage/internal/usecases/v1/files/list"
	"filestorage/internal/usecases/v1/files/processjobs"
	"filestorage/internal/usecases/v1/files/remove"
	"filestorage/internal/usecases/v1/files/upload"
	"filestorage/pkg/filestorage"
	"filestorage/pkg/httpmw"
	"filestorage/pkg/httpout"
	"filestorage/pkg/httpsrv"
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

	repository, err := postgres.New(ctx, cfg.Postgres)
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
	server := httpsrv.NewServer(cfg.HTTP, httpmw.New(log, respond, traces), log)
	if err := server.RegisterRoutes(
		list.Route(list.New(repository), respond),
		upload.Route(upload.New(repository, storage, cfg.Upload), respond, log, cfg.Upload),
		download.Route(download.New(repository, storage), respond, log),
		remove.Route(remove.New(repository), respond),
	); err != nil {
		return fmt.Errorf("register HTTP routes: %w", err)
	}

	jobs := processjobs.New(repository, storage, traces.Tracer("filestorage/jobs"))
	worker := processjobs.NewWorker(jobs, log)
	stopWorker := worker.Start(ctx)
	defer stopWorker()

	if err := server.Run(ctx); err != nil {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	return nil
}
