package recoverupload

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"filestorage/internal/domain"
)

func TestRecoverUploadKeepsContentWhenVerificationFails(t *testing.T) {
	t.Parallel()
	db, disk := NewMockPostgres(t), NewMockStorage(t)
	in := Input{StorageID: uuid.New(), LeaseToken: uuid.New()}
	file, err := domain.RestoreFileMeta(5, domain.FileMetaInput{
		OriginalName: "report.txt", StoredName: in.StorageID, Size: 3, MIMEType: "text/plain",
		UploadedAt: time.Now(), State: domain.FileUploading,
	})
	require.NoError(t, err)
	db.EXPECT().InTransaction(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }).Once()
	db.EXPECT().LockFileJob(mock.Anything, in.StorageID, &in.LeaseToken).Return(true, nil).Once()
	db.EXPECT().GetFileMetaByStorageID(mock.Anything, in.StorageID).Return(file, nil).Once()
	diskErr := errors.New("disk unavailable")
	disk.EXPECT().Verify(in.StorageID, file.Size()).Return(false, diskErr).Once()

	require.ErrorIs(t, New(db, disk).RecoverUpload(t.Context(), in), diskErr)
}
