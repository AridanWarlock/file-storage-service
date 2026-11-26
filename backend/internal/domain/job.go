package domain

import "github.com/google/uuid"

type FileOperation string

const (
	StageUpload   FileOperation = "staging"
	PublishUpload FileOperation = "publish"
	RemoveContent FileOperation = "delete"
)

type FileJob struct {
	StorageID uuid.UUID
	Token     uuid.UUID
	Operation FileOperation
}
