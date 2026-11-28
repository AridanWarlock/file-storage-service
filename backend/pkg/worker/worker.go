package worker

import (
	"context"
	"errors"
	"time"

	"filestorage/pkg/logger"
)

type Task interface {
	Run(ctx context.Context) error
}

type Worker struct {
	delay time.Duration
	task  Task
	log   logger.Logger
}

func New(delay time.Duration, task Task, log logger.Logger) *Worker {
	return &Worker{delay: delay, task: task, log: log}
}

func (w *Worker) Start(parent context.Context) func() {
	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.run(ctx)
	}()
	return func() {
		cancel()
		<-done
	}
}

func (w *Worker) run(ctx context.Context) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if ctx.Err() != nil {
				return
			}
			if err := w.task.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
				w.log.Error().Err(err).Msg("process file jobs")
			}
			timer.Reset(w.delay)
		}
	}
}
