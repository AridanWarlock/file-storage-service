package postgres

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"filestorage/internal/domain"
)

type fileMetaRow struct {
	ID           int64            `db:"id"`
	OriginalName string           `db:"original_file_name"`
	StoredName   uuid.UUID        `db:"stored_file_name"`
	Size         int64            `db:"file_size"`
	MIMEType     string           `db:"mime_type"`
	UploadedAt   time.Time        `db:"upload_date"`
	State        domain.FileState `db:"state"`
}

func (r *fileMetaRow) fromDomain(file domain.FileMeta) {
	r.ID = file.ID()
	r.OriginalName = file.OriginalName()
	r.StoredName = file.StoredName()
	r.Size = file.Size()
	r.MIMEType = file.MIMEType()
	r.UploadedAt = file.UploadedAt()
	r.State = file.State()
}

func (r fileMetaRow) toDomain() (domain.FileMeta, error) {
	file, err := domain.RestoreFileMeta(r.ID, domain.FileMetaInput{
		OriginalName: r.OriginalName,
		StoredName:   r.StoredName,
		Size:         r.Size,
		MIMEType:     r.MIMEType,
		UploadedAt:   r.UploadedAt,
		State:        r.State,
	})
	if err != nil {
		return domain.FileMeta{}, fmt.Errorf("invalid persisted file metadata for ID %d: %v", r.ID, err)
	}
	return file, nil
}
