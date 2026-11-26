package processjobs

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
)

func TestRunContinuesAfterFailedFileOperation(t *testing.T) {
	t.Parallel()
	db, volume := NewMockPostgres(t), NewMockVolume(t)
	first := domain.FileJob{StorageID: uuid.New(), Operation: domain.PublishUpload}
	second := domain.FileJob{StorageID: uuid.New(), Operation: domain.RemoveContent}
	diskErr := errors.New("disk unavailable")
	db.EXPECT().ClaimFileJobs(mock.Anything, core.PageLimit(16)).
		Return([]domain.FileJob{first, second}, nil).Once()
	volume.EXPECT().Publish(first.StorageID).Return(diskErr).Once()
	volume.EXPECT().Remove(second.StorageID).Return(nil).Once()
	db.EXPECT().CompleteFileJob(mock.Anything, second).Return(nil).Once()

	require.ErrorIs(t, New(db, volume).Run(t.Context()), diskErr)
}
