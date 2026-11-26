package upload

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
	"filestorage/pkg/filestorage"
)

func TestUploadStagesFilesConcurrently(t *testing.T) {
	t.Parallel()
	db, disk := NewMockPostgres(t), NewMockVolume(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	bothStarted := make(chan uuid.UUID, 2)
	release := make(chan struct{})
	db.EXPECT().ReserveUploads(mock.Anything, mock.Anything).Return(nil).Once()
	disk.EXPECT().Stage(mock.Anything, mock.Anything, mock.Anything, int64(MaxFileBytes)).
		RunAndReturn(func(ctx context.Context, id uuid.UUID, reader io.Reader, _ int64) (filestorage.Content, error) {
			bothStarted <- id
			select {
			case <-release:
				content, err := io.ReadAll(reader)
				return filestorage.Content{Size: int64(len(content)), MIMEType: "text/plain"}, err
			case <-ctx.Done():
				return filestorage.Content{}, ctx.Err()
			}
		}).Twice()
	db.EXPECT().ActivateUploads(mock.Anything, mock.MatchedBy(func(files []domain.Attributes) bool {
		return len(files) == 2 && files[0].OriginalName() == "one.txt" && files[1].Size() == 6
	})).Return(nil, nil).Once()

	done := make(chan error, 1)
	go func() {
		_, err := New(db, disk).UploadFiles(ctx, Input{Files: []File{
			{Name: " one.txt ", Content: strings.NewReader("first")},
			{Name: "two.txt", Content: strings.NewReader("second")},
		}})
		done <- err
	}()
	var ids []uuid.UUID
	for range 2 {
		select {
		case id := <-bothStarted:
			ids = append(ids, id)
		case <-ctx.Done():
		}
	}
	close(release)
	require.NoError(t, <-done)
	require.Len(t, ids, 2)
	require.NotEqual(t, ids[0], ids[1])
}

func TestUploadExpiresReservationsOnFailure(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		writeError error
		dbError    error
	}{
		{name: "cannot stage", writeError: errors.New("disk unavailable")},
		{name: "ambiguous activation", dbError: errs.CommitUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db, disk := NewMockPostgres(t), NewMockVolume(t)
			var reserved []uuid.UUID
			db.EXPECT().ReserveUploads(mock.Anything, mock.Anything).
				Run(func(_ context.Context, ids []uuid.UUID) { reserved = ids }).Return(nil).Once()
			disk.EXPECT().Stage(mock.Anything, mock.Anything, mock.Anything, int64(MaxFileBytes)).
				Return(filestorage.Content{Size: 1, MIMEType: "text/plain"}, tc.writeError).Once()
			if tc.writeError == nil {
				db.EXPECT().ActivateUploads(mock.Anything, mock.Anything).Return(nil, tc.dbError).Once()
			}
			db.EXPECT().ExpireUploads(mock.Anything, mock.MatchedBy(func(ids []uuid.UUID) bool {
				return len(ids) == 1 && ids[0] == reserved[0]
			})).Return(nil).Once()

			_, err := New(db, disk).UploadFiles(t.Context(), Input{Files: []File{
				{Name: "one.txt", Content: strings.NewReader("a")},
			}})
			expected := tc.writeError
			if expected == nil {
				expected = tc.dbError
			}
			require.ErrorIs(t, err, expected)
		})
	}
}
