package upload

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/errs"
	"file-storage-service/pkg/fileservice"
)

func TestUploadFilesHandlesCommitErrors(t *testing.T) {
	t.Parallel()

	insertErr := errors.New("insert rejected")
	for _, tc := range []struct {
		name       string
		err        error
		cleanup    bool
		cleanupErr error
	}{
		{name: "confirmed failure", err: insertErr, cleanup: true},
		{name: "cleanup failure", err: insertErr, cleanup: true, cleanupErr: errors.New("disk refused removal")},
		{name: "unknown outcome", err: errs.CommitUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db, disk := NewMockPostgres(t), NewMockFileStorage(t)

			var storedName string
			disk.EXPECT().Write(mock.Anything, mock.Anything, mock.Anything, int64(MaxFileBytes)).
				Run(func(_ context.Context, name string, content io.Reader, _ int64) {
					storedName = name
					id, err := uuid.Parse(name)
					require.NoError(t, err)
					require.Equal(t, uuid.Version(4), id.Version())
					data, err := io.ReadAll(content)
					require.NoError(t, err)
					require.Equal(t, "test", string(data))
				}).
				Return(fileservice.Content{Size: 4, MIMEType: "text/plain"}, nil).Once()
			db.EXPECT().AddFiles(mock.Anything, mock.MatchedBy(func(files []domain.Attributes) bool {
				return len(files) == 1 && files[0].OriginalName() == "test.txt" && files[0].StoredName().String() == storedName
			})).Return(nil, tc.err).Once()
			if tc.cleanup {
				disk.EXPECT().Remove(mock.MatchedBy(func(name string) bool { return name == storedName })).
					Return(tc.cleanupErr).Once()
			}

			_, err := New(db, disk).UploadFiles(t.Context(), Input{Files: func(yield func(File, error) bool) {
				yield(File{Name: "test.txt", Content: strings.NewReader("test")}, nil)
			}})
			require.ErrorIs(t, err, tc.err)
			if tc.cleanupErr != nil {
				require.ErrorIs(t, err, errs.CleanupFailed)
				require.ErrorIs(t, err, tc.cleanupErr)
			}
		})
	}
}
