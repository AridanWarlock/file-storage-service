package postgres

import (
	"fmt"

	"filestorage/internal/adapter/postgres/queries"
	"filestorage/internal/domain"
)

func toFileMeta(row queries.FileMeta) domain.FileMeta {
	file, err := domain.RestoreFileMeta(row.ID, domain.FileMetaInput{
		OriginalName: row.OriginalFileName,
		StoredName:   row.StoredFileName,
		Size:         row.FileSize,
		MIMEType:     row.MIMEType,
		UploadedAt:   row.UploadDate,
		State:        domain.FileState(row.State),
	})
	if err != nil {
		panic(fmt.Errorf("invalid persisted file metadata for ID %d: %w", row.ID, err))
	}
	return file
}

func createFileMetaParams(file domain.FileMeta) queries.CreateFileMetaParams {
	return queries.CreateFileMetaParams{
		OriginalFileName: file.OriginalName(),
		StoredFileName:   file.StoredName(),
		FileSize:         file.Size(),
		MIMEType:         file.MIMEType(),
		UploadDate:       file.UploadedAt(),
		State:            string(file.State()),
	}
}
