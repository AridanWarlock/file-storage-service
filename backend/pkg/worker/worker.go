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

func (w *Worker) Run(ctx context.Context) error {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
			if ctx.Err() != nil {
				return nil
			}
			if err := w.task.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
				w.log.Error().Err(err).Msg("process file jobs")
			}
			timer.Reset(w.delay)
		}
	}
}
