package postgres

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"filestorage/internal/domain"
)

type fileRow struct {
	ID           int64            `db:"id"`
	OriginalName string           `db:"original_file_name"`
	StoredName   uuid.UUID        `db:"stored_file_name"`
	Size         int64            `db:"file_size"`
	MIMEType     string           `db:"mime_type"`
	UploadedAt   time.Time        `db:"upload_date"`
	State        domain.FileState `db:"state"`
	ExpiresAt    *time.Time       `db:"expires_at"`
}

func (r fileRow) toDomain() domain.FileMeta {
	file, err := domain.RestoreFileMeta(r.ID, domain.FileMetaInput{
		OriginalName: r.OriginalName,
		StoredName:   r.StoredName,
		Size:         r.Size,
		MIMEType:     r.MIMEType,
		UploadedAt:   r.UploadedAt,
		State:        r.State,
		ExpiresAt:    r.ExpiresAt,
	})
	if err != nil {
		panic(fmt.Errorf("invalid persisted file metadata for ID %d: %w", r.ID, err))
	}
	return file
}
