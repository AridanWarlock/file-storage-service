package upload

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
)

func TestUploadPreservesResultsAfterOperationalFailures(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	db, disk := NewMockPostgres(t), NewMockStorage(t)
	var finalized bool
	db.EXPECT().InTransaction(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			err := fn(ctx)
			if finalized {
				cancel()
			}
			return err
		}).Times(3)
	var ids []uuid.UUID
	db.EXPECT().CreateFileMeta(mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, file domain.FileMeta) (domain.FileMeta, error) {
			ids = append(ids, file.StoredName())
			return domain.RestoreFileMeta(int64(len(ids)), domain.FileMetaInput{
				OriginalName: file.OriginalName(), StoredName: file.StoredName(), Size: file.Size(),
				MIMEType: file.MIMEType(), UploadedAt: file.UploadedAt(), State: file.State(),
			})
		}).Twice()
	db.EXPECT().EnqueueFileJobs(mock.Anything, mock.Anything).
		Run(func(_ context.Context, jobs []domain.FileJob) {
			require.Len(t, jobs, 1)
			require.Equal(t, ids[len(ids)-1], jobs[0].StorageID())
			require.Equal(t, domain.FileRecoverUpload, jobs[0].Operation())
			require.True(t, jobs[0].AvailableAt().After(time.Now()))
		}).Return(nil).Twice()
	diskErr := errors.New("write failed")
	first := mock.MatchedBy(func(id uuid.UUID) bool { return len(ids) > 0 && ids[0] == id })
	disk.EXPECT().Write(mock.Anything, first, mock.Anything, int64(1)).Return(diskErr).Once()
	db.EXPECT().ExpediteUpload(mock.Anything, first).Return(nil).Once()

	second := mock.MatchedBy(func(id uuid.UUID) bool { return len(ids) == 2 && ids[1] == id })
	disk.EXPECT().Write(mock.Anything, second, mock.Anything, int64(2)).Return(nil).Once()
	db.EXPECT().LockFileJob(mock.Anything, second, (*uuid.UUID)(nil)).Return(true, nil).Once()
	db.EXPECT().MarkFileLoaded(mock.Anything, second).Return(nil).Once()
	db.EXPECT().DeleteFileJob(mock.Anything, second).
		Run(func(_ context.Context, _ uuid.UUID) { finalized = true }).Return(nil).Once()

	cfg := Config{MaxFiles: 3, MaxFileBytes: 10}
	out, err := New(db, disk, cfg).UploadFiles(ctx, Input{Files: []Part{
		{Name: "first.txt", Size: 1, Content: strings.NewReader("a")},
		{Name: " second.txt ", Size: 2, Content: strings.NewReader("ok")},
		{Name: "third.txt", Size: 2, Content: strings.NewReader("ok")},
	}})
	require.NoError(t, err)
	require.Len(t, out.Files, 3)
	require.ErrorIs(t, out.Files[0].Err, diskErr)
	require.NoError(t, out.Files[1].Err)
	require.Equal(t, domain.FileLoaded, out.Files[1].State)
	require.Equal(t, "second.txt", out.Files[1].Name)
	require.ErrorIs(t, out.Files[2].Err, context.Canceled)
}

func TestUploadRejectsEntireInvalidBatchBeforeStoringAnyFile(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		part Part
	}{
		{name: "empty file", part: Part{Name: "empty.txt", Content: strings.NewReader("")}},
		{name: "invalid name", part: Part{Name: "..", Size: 1, Content: strings.NewReader("x")}},
		{name: "too large", part: Part{Name: "large.txt", Size: 11, Content: strings.NewReader("12345678901")}},
		{name: "truncated header", part: Part{Name: "short.txt", Size: 2, Content: strings.NewReader("x")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := Config{MaxFiles: 2, MaxFileBytes: 10}
			in := Input{Files: []Part{{Name: "valid.txt", Size: 2, Content: strings.NewReader("ok")}, tc.part}}
			out, err := New(NewMockPostgres(t), NewMockStorage(t), cfg).UploadFiles(t.Context(), in)
			require.ErrorIs(t, err, errs.InvalidInput)
			require.Empty(t, out.Files)
		})
	}
}

func TestUploadReportsFileLimitInReadableUnits(t *testing.T) {
	t.Parallel()
	const limit = 256 << 20
	in := Input{Files: []Part{{Name: "large.txt", Size: limit + 1, Content: strings.NewReader("")}}}
	err := in.Validate(Config{MaxFiles: 1, MaxFileBytes: limit})

	require.ErrorIs(t, err, errs.InvalidInput)
	require.ErrorContains(t, err, "не более 256 МиБ")
}
