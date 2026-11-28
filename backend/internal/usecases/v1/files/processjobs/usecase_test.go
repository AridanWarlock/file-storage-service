package processjobs

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace/noop"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
)

func TestRunRecoversUploadAfterAnotherJobFails(t *testing.T) {
	t.Parallel()
	db, storage := NewMockPostgres(t), NewMockStorage(t)
	first := domain.FileJob{StorageID: uuid.New(), Operation: domain.FileRemoveContent}
	second := domain.FileJob{StorageID: uuid.New(), Token: uuid.New(), Operation: domain.FileRecoverUpload}
	now := time.Now()
	expiry := now.Add(time.Minute)
	file, err := domain.RestoreFileMeta(5, domain.FileMetaInput{
		OriginalName: "report.txt", StoredName: second.StorageID, Size: 3, MIMEType: "text/plain",
		UploadedAt: now, State: domain.FileUploading, ExpiresAt: &expiry,
	})
	require.NoError(t, err)
	db.EXPECT().ClaimFileJobs(mock.Anything, core.PageLimit(16)).
		Return([]domain.FileJob{first, second}, nil).Once()
	diskErr := errors.New("disk unavailable")
	storage.EXPECT().Remove(first.StorageID).Return(diskErr).Once()
	db.EXPECT().GetFileByStorageID(mock.Anything, second.StorageID).Return(file, nil).Once()
	storage.EXPECT().Recover(second.StorageID, file.Size()).Return(true, nil).Once()
	db.EXPECT().InTransaction(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }).Once()
	db.EXPECT().LockFileJob(mock.Anything, second.StorageID, &second.Token).Return(true, nil).Once()
	db.EXPECT().MarkFileLoaded(mock.Anything, second.StorageID).Return(nil).Once()
	db.EXPECT().DeleteFileJob(mock.Anything, second.StorageID).Return(nil).Once()

	tracer := noop.NewTracerProvider().Tracer("test")
	require.ErrorIs(t, New(db, storage, tracer).Run(t.Context()), diskErr)
}
