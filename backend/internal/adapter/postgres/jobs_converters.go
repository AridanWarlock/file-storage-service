package postgres

import (
	"time"

	"github.com/google/uuid"

	"filestorage/internal/domain"
)

type fileJobRow struct {
	StorageID   uuid.UUID            `db:"storage_id"`
	Operation   domain.FileOperation `db:"operation"`
	AvailableAt time.Time            `db:"available_at"`
	Token       *uuid.UUID           `db:"token"`
}

func (r *fileJobRow) fromDomain(job domain.FileJob) {
	r.StorageID = job.StorageID()
	r.Operation = job.Operation()
	r.AvailableAt = job.AvailableAt()
	r.Token = job.LeaseToken()
}

func (r fileJobRow) toDomain() domain.FileJob {
	return domain.RestoreFileJob(domain.FileJobInput{
		StorageID: r.StorageID, Operation: r.Operation, AvailableAt: r.AvailableAt,
	}, r.Token)
}
