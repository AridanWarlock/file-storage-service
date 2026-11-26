package filemeta

import (
	"time"

	"file-storage-service/internal/domain"
)

type DTO struct {
	ID         int64     `json:"id"`
	FileName   string    `json:"fileName"`
	FileSize   int64     `json:"fileSize"`
	UploadDate time.Time `json:"uploadDate"`
	MIMEType   string    `json:"mimeType"`
}

func FromFiles(files []domain.File) []DTO {
	result := make([]DTO, 0, len(files))
	for _, file := range files {
		attrs := file.Attributes()
		result = append(result, DTO{
			ID:         int64(file.ID()),
			FileName:   attrs.OriginalName(),
			FileSize:   attrs.Size(),
			UploadDate: attrs.UploadedAt(),
			MIMEType:   attrs.MIMEType(),
		})
	}
	return result
}
