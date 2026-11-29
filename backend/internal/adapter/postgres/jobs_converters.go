package postgres

import (
	"time"

	"github.com/google/uuid"

	"filestorage/internal/adapter/postgres/queries"
	"filestorage/internal/domain"
)

func toFileJob(row queries.FileJob) domain.FileJob {
	return domain.RestoreFileJob(domain.FileJobInput{
		StorageID:   row.StorageID,
		Operation:   domain.FileOperation(row.Operation),
		AvailableAt: row.AvailableAt,
	}, row.Token)
}

func enqueueFileJobsParams(jobs []domain.FileJob) queries.EnqueueFileJobsParams {
	params := queries.EnqueueFileJobsParams{
		StorageIds:     make([]uuid.UUID, len(jobs)),
		Operations:     make([]string, len(jobs)),
		AvailableTimes: make([]time.Time, len(jobs)),
	}
	for i, job := range jobs {
		params.StorageIds[i] = job.StorageID()
		params.Operations[i] = string(job.Operation())
		params.AvailableTimes[i] = job.AvailableAt()
	}
	return params
}
