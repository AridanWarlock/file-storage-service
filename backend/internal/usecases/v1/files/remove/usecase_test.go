package remove

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/errs"
)

func TestDeleteFilesReportsMissingContentAndContinues(t *testing.T) {
	t.Parallel()
	db, disk := NewMockPostgres(t), NewMockFileStorage(t)
	first := fixtureFile(t, 1, "00000000000000000000000000000001")
	second := fixtureFile(t, 2, "00000000000000000000000000000002")
	ids := []domain.FileID{1, 3, 2, 2}

	db.EXPECT().FindFiles(mock.Anything, ids).Return([]domain.File{first, second}, nil).Once()
	disk.EXPECT().Remove(string(first.Attributes().StoredName())).Return(errs.NotFound).Once()
	db.EXPECT().DeleteFileMetadata(mock.Anything, first.ID()).Return(nil).Once()
	disk.EXPECT().Remove(string(second.Attributes().StoredName())).Return(nil).Once()
	db.EXPECT().DeleteFileMetadata(mock.Anything, second.ID()).Return(nil).Once()

	out, err := New(db, disk).DeleteFiles(t.Context(), Input{IDs: ids})
	require.NoError(t, err)
	require.Equal(t, []domain.FileID{2}, out.DeletedIDs)
	require.Len(t, out.Failures, 2)
	require.Equal(t, first.ID(), out.Failures[0].ID)
	require.ErrorIs(t, out.Failures[0].Cause, domain.ErrContentMissing)
	require.Equal(t, domain.FileID(3), out.Failures[1].ID)
	require.ErrorIs(t, out.Failures[1].Cause, errs.NotFound)
}

func TestDeleteFilesRejectsInvalidIDsBeforeStorage(t *testing.T) {
	t.Parallel()
	db, disk := NewMockPostgres(t), NewMockFileStorage(t)
	_, err := New(db, disk).DeleteFiles(t.Context(), Input{IDs: []domain.FileID{1, 0}})
	require.ErrorIs(t, err, errs.InvalidInput)
}

func TestDeleteFilesFinishesMetadataAfterCancellation(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	db, disk := NewMockPostgres(t), NewMockFileStorage(t)
	file := fixtureFile(t, 1, "00000000000000000000000000000001")
	ids := []domain.FileID{file.ID()}

	db.EXPECT().FindFiles(mock.Anything, ids).Return([]domain.File{file}, nil).Once()
	disk.EXPECT().Remove(string(file.Attributes().StoredName())).
		Run(func(string) { cancel() }).Return(nil).Once()
	db.EXPECT().DeleteFileMetadata(mock.Anything, file.ID()).
		Run(func(finalizeCtx context.Context, _ domain.FileID) {
			require.NoError(t, finalizeCtx.Err())
			_, bounded := finalizeCtx.Deadline()
			require.True(t, bounded)
		}).Return(nil).Once()

	out, err := New(db, disk).DeleteFiles(ctx, Input{IDs: ids})
	require.NoError(t, err)
	require.Equal(t, ids, out.DeletedIDs)
}

func fixtureFile(t *testing.T, id domain.FileID, name domain.StoredName) domain.File {
	t.Helper()
	file, err := domain.NewFile(id, domain.AttributesInput{
		OriginalName: "example.txt",
		StoredName:   name,
		Size:         10,
		MIMEType:     "text/plain",
		UploadedAt:   time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC),
	})
	require.NoError(t, err)
	return file
}
