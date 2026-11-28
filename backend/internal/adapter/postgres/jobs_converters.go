package postgres

import (
	"github.com/google/uuid"

	"filestorage/internal/domain"
)

type jobRow struct {
	StorageID uuid.UUID            `db:"storage_id"`
	Token     uuid.UUID            `db:"token"`
	Operation domain.FileOperation `db:"operation"`
}

func (r jobRow) toDomain() domain.FileJob {
	return domain.FileJob{StorageID: r.StorageID, Operation: r.Operation, Token: r.Token}
}
