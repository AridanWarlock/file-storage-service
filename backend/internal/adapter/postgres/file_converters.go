package postgres

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"filestorage/internal/domain"
)

type fileRow struct {
	ID           int64     `db:"id"`
	OriginalName string    `db:"original_file_name"`
	StoredName   uuid.UUID `db:"stored_file_name"`
	Size         int64     `db:"file_size"`
	MIMEType     string    `db:"mime_type"`
	UploadedAt   time.Time `db:"upload_date"`
}

func newFileRow(a domain.Attributes) fileRow {
	return fileRow{
		OriginalName: a.OriginalName(),
		StoredName:   a.StoredName(),
		Size:         a.Size(),
		MIMEType:     a.MIMEType(),
		UploadedAt:   a.UploadedAt(),
	}
}

func (r fileRow) Values() []any {
	return []any{
		r.OriginalName,
		r.StoredName,
		r.Size,
		r.MIMEType,
		r.UploadedAt,
	}
}

func (r fileRow) toDomain() domain.File {
	file, err := domain.RestoreFile(domain.FileID(r.ID), domain.AttributesInput{
		OriginalName: r.OriginalName,
		StoredName:   r.StoredName,
		Size:         r.Size,
		MIMEType:     r.MIMEType,
		UploadedAt:   r.UploadedAt,
	})
	if err != nil {
		panic(fmt.Errorf("invalid persisted file metadata for ID %d: %w", r.ID, err))
	}
	return file
}

func toFiles(rows []fileRow) []domain.File {
	files := make([]domain.File, len(rows))
	for i, row := range rows {
		files[i] = row.toDomain()
	}
	return files
}
