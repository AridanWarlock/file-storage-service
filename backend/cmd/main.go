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
	"filestorage/pkg/worker"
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

	repository, err := postgres.New(ctx, cfg.Postgres)
	if err != nil {
		return fmt.Errorf("initialize metadata repository: %w", err)
	}
	defer repository.Close()

	volume, err := filestorage.NewVolume(cfg.Storage)
	if err != nil {
		return fmt.Errorf("initialize file volume: %w", err)
	}
	defer func() {
		if closeErr := volume.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close file volume: %w", closeErr))
		}
	}()

	respond := httpout.NewResponder(log)
	server := httpsrv.New(cfg.HTTP, httpmw.New(log, respond), log,
		list.Route(list.New(repository), respond),
		upload.Route(upload.New(repository, volume), respond),
		download.Route(download.New(repository, volume), respond, log),
		remove.Route(remove.New(repository), respond),
	)

	workerCtx, cancelWorker := context.WithCancel(context.WithoutCancel(ctx))
	done := make(chan struct{})
	go func() {
		defer close(done)
		worker.Run(workerCtx, 500*time.Millisecond, processjobs.New(repository, volume), log)
	}()
	defer func() {
		cancelWorker()
		<-done
	}()

	if err := server.Run(ctx); err != nil {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	return nil
}
