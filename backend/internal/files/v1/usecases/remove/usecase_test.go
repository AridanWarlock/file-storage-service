package remove

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
)

func TestDeleteFilesReportsEachIDAndContinuesAfterFailure(t *testing.T) {
	t.Parallel()
	db, remover := NewMockPostgres(t), NewMockContentRemover(t)
	txn, cancel := context.WithCancel(t.Context())
	defer cancel()
	ids := []int64{1, 2, 3, 1}
	first := fileToDelete(t, 1)
	third := fileToDelete(t, 3)
	db.EXPECT().InTransaction(mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, fn func(context.Context) error) error { return fn(txn) }).Once()
	db.EXPECT().MarkFilesToDelete(txn, ids).Return([]domain.FileMeta{third, first}, nil).Once()
	db.EXPECT().EnqueueFileJobs(txn, mock.Anything).
		Run(func(_ context.Context, jobs []domain.FileJob) {
			require.Len(t, jobs, 2)
			require.ElementsMatch(t, []uuid.UUID{first.StoredName(), third.StoredName()}, []uuid.UUID{jobs[0].StorageID(), jobs[1].StorageID()})
			for _, job := range jobs {
				require.Equal(t, domain.FileRemoveContent, job.Operation())
			}
		}).Return(nil).Once()

	storageErr := errors.New("disk unavailable")
	remover.EXPECT().RemovePendingContent(t.Context(), first.StoredName()).Return(storageErr).Once()
	remover.EXPECT().RemovePendingContent(t.Context(), third.StoredName()).Return(nil).Once()

	out, err := New(db, remover).DeleteFiles(t.Context(), Input{IDs: ids})
	require.NoError(t, err)
	require.Equal(t, []Result{{ID: 1, Err: storageErr}, {ID: 2, Err: errs.NotFound}, {ID: 3}, {ID: 1, Err: storageErr}}, out)
}

func TestDeleteFilesRejectsInvalidIDsBeforeStorage(t *testing.T) {
	t.Parallel()
	_, err := New(NewMockPostgres(t), NewMockContentRemover(t)).DeleteFiles(t.Context(), Input{IDs: []int64{1, 0}})
	require.ErrorIs(t, err, errs.InvalidInput)
}

func fileToDelete(t *testing.T, id int64) domain.FileMeta {
	t.Helper()
	file, err := domain.RestoreFileMeta(id, domain.FileMetaInput{
		OriginalName: "report.txt",
		StoredName:   uuid.New(),
		Size:         3,
		MIMEType:     "text/plain",
		UploadedAt:   time.Now(),
		State:        domain.FileToDelete,
	})
	require.NoError(t, err)
	return file
}
