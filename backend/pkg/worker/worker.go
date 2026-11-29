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
	task  Task
	delay time.Duration
	log   logger.Logger
}

func New(task Task, delay time.Duration, log logger.Logger) *Worker {
	return &Worker{task: task, delay: delay, log: log}
}

func (w *Worker) Start(ctx context.Context) func() {
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.run(ctx)
	}()
	return func() { <-done }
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
