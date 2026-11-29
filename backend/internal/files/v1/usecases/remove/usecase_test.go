package remove

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
)

func TestDeleteFilesMarksAndEnqueuesInsideTransaction(t *testing.T) {
	t.Parallel()
	db := NewMockPostgres(t)
	txn, cancel := context.WithCancel(t.Context())
	defer cancel()
	ids := []int64{1, 2}
	stored := []uuid.UUID{uuid.New()}
	db.EXPECT().InTransaction(mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, fn func(context.Context) error) error { return fn(txn) }).Once()
	db.EXPECT().MarkFilesToDelete(txn, ids).Return(stored, nil).Once()
	db.EXPECT().EnqueueFileJobs(txn, mock.Anything).
		Run(func(_ context.Context, jobs []domain.FileJob) {
			require.Len(t, jobs, 1)
			require.Equal(t, stored[0], jobs[0].StorageID())
			require.Equal(t, domain.FileRemoveContent, jobs[0].Operation())
		}).Return(nil).Once()

	require.NoError(t, New(db).DeleteFiles(t.Context(), Input{IDs: ids}))
}

func TestDeleteFilesReportsMissingBatch(t *testing.T) {
	t.Parallel()
	db := NewMockPostgres(t)
	ids := []int64{1, 2}
	db.EXPECT().InTransaction(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }).Once()
	db.EXPECT().MarkFilesToDelete(mock.Anything, ids).Return(nil, nil).Once()
	require.ErrorIs(t, New(db).DeleteFiles(t.Context(), Input{IDs: ids}), errs.NotFound)
}

func TestDeleteFilesRejectsInvalidIDsBeforeStorage(t *testing.T) {
	t.Parallel()
	db := NewMockPostgres(t)
	require.ErrorIs(t, New(db).DeleteFiles(t.Context(), Input{IDs: []int64{1, 0}}), errs.InvalidInput)
}
