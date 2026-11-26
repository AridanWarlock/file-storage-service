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

func Run(ctx context.Context, delay time.Duration, task Task, log logger.Logger) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if err := task.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
				log.Error().Err(err).Msg("process file jobs")
			}
			timer.Reset(delay)
		}
	}
}
