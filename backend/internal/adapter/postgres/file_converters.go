package postgres

import (
	"fmt"
	"time"

	"file-storage-service/internal/domain"
)

type fileRow struct {
	id           int64
	originalName string
	storedName   string
	size         int64
	mimeType     string
	uploadedAt   time.Time
}

func newFileRow(a domain.Attributes) fileRow {
	return fileRow{
		originalName: a.OriginalName(),
		storedName:   string(a.StoredName()),
		size:         a.Size(),
		mimeType:     a.MIMEType(),
		uploadedAt:   a.UploadedAt(),
	}
}

func (r fileRow) Values() []any {
	return []any{r.originalName, r.storedName, r.size, r.mimeType, r.uploadedAt}
}

type scanner interface {
	Scan(...any) error
}

func scanFile(row scanner) (domain.File, error) {
	var r fileRow
	if err := row.Scan(&r.id, &r.originalName, &r.storedName, &r.size, &r.mimeType, &r.uploadedAt); err != nil {
		return domain.File{}, err
	}
	return r.file(), nil
}

func (r fileRow) file() domain.File {
	file, err := domain.RestoreFile(domain.FileID(r.id), domain.AttributesInput{
		OriginalName: r.originalName,
		StoredName:   domain.StoredName(r.storedName),
		Size:         r.size,
		MIMEType:     r.mimeType,
		UploadedAt:   r.uploadedAt,
	})
	if err != nil {
		panic(fmt.Errorf("invalid persisted file metadata for ID %d: %w", r.id, err))
	}
	return file
}
