package domain

import (
	"github.com/google/uuid"
)

type FileOperation string

const (
	FileRecoverUpload FileOperation = "upload"
	FileRemoveContent FileOperation = "delete"
)

type FileJob struct {
	StorageID uuid.UUID
	Token     uuid.UUID
	Operation FileOperation
}
