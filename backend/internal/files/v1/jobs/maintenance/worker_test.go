package maintenance

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"filestorage/internal/domain"
	"filestorage/internal/files/v1/usecases/recoverupload"
	"filestorage/internal/files/v1/usecases/removecontent"
)

func TestTaskContinuesAfterJobFails(t *testing.T) {
	t.Parallel()
	db := NewMockPostgres(t)
	token := uuid.New()
	first := domain.RestoreFileJob(domain.FileJobInput{
		StorageID: uuid.New(), Operation: domain.FileRemoveContent, AvailableAt: time.Now(),
	}, &token)
	second := domain.RestoreFileJob(domain.FileJobInput{
		StorageID: uuid.New(), Operation: domain.FileRecoverUpload, AvailableAt: time.Now(),
	}, &token)
	db.EXPECT().ClaimFileJobs(mock.Anything, batchSize).Return([]domain.FileJob{first, second}, nil).Once()

	diskErr := errors.New("disk unavailable")
	var recovered bool
	task := task{
		postgres: db,
		recover: recoverFunc(func(_ context.Context, in recoverupload.Input) error {
			require.Equal(t, recoverupload.Input{StorageID: second.StorageID(), LeaseToken: token}, in)
			recovered = true
			return nil
		}),
		remove: removeFunc(func(_ context.Context, in removecontent.Input) error {
			require.Equal(t, removecontent.Input{StorageID: first.StorageID(), LeaseToken: token}, in)
			return diskErr
		}),
	}
	require.ErrorIs(t, task.Run(t.Context()), diskErr)
	require.True(t, recovered)
}

type recoverFunc func(context.Context, recoverupload.Input) error

func (f recoverFunc) RecoverUpload(ctx context.Context, in recoverupload.Input) error {
	return f(ctx, in)
}

type removeFunc func(context.Context, removecontent.Input) error

func (f removeFunc) RemoveContent(ctx context.Context, in removecontent.Input) error {
	return f(ctx, in)
}
