package domain

import (
	"time"

	"github.com/google/uuid"
)

type FileOperation string

const (
	FileRecoverUpload FileOperation = "upload"
	FileRemoveContent FileOperation = "delete"
)

type FileJobInput struct {
	StorageID   uuid.UUID
	Operation   FileOperation
	AvailableAt time.Time
}

type FileJob struct {
	storageID   uuid.UUID
	operation   FileOperation
	availableAt time.Time
	leaseToken  *uuid.UUID
}

func NewFileJob(in FileJobInput) FileJob {
	return RestoreFileJob(in, nil)
}

func RestoreFileJob(in FileJobInput, token *uuid.UUID) FileJob {
	job := FileJob{storageID: in.StorageID, operation: in.Operation, availableAt: in.AvailableAt}
	if token != nil {
		value := *token
		job.leaseToken = &value
	}
	return job
}

func (j FileJob) StorageID() uuid.UUID     { return j.storageID }
func (j FileJob) Operation() FileOperation { return j.operation }
func (j FileJob) AvailableAt() time.Time   { return j.availableAt }

func (j FileJob) LeaseToken() *uuid.UUID {
	if j.leaseToken == nil {
		return nil
	}
	token := *j.leaseToken
	return &token
}
