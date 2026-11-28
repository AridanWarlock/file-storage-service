package processjobs

import (
	"time"

	"filestorage/pkg/logger"
	"filestorage/pkg/worker"
)

func NewWorker(task *Usecase, log logger.Logger) *worker.Worker {
	return worker.New(500*time.Millisecond, task, log)
}
