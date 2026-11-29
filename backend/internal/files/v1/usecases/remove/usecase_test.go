package remove

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"filestorage/pkg/errs"
)

func TestDeleteFilesReturnsScheduledIDs(t *testing.T) {
	t.Parallel()
	db := NewMockPostgres(t)
	in := Input{IDs: []int64{1, 2, 3, 1}}
	db.EXPECT().ScheduleFileRemovals(mock.Anything, in.IDs).Return([]int64{3, 1}, nil).Once()

	scheduled, err := New(db).DeleteFiles(t.Context(), in)

	require.NoError(t, err)
	require.Equal(t, []int64{3, 1}, scheduled)
}

func TestDeleteFilesRejectsInvalidIDsBeforeStorage(t *testing.T) {
	t.Parallel()
	_, err := New(NewMockPostgres(t)).DeleteFiles(t.Context(), Input{IDs: []int64{1, 0}})
	require.ErrorIs(t, err, errs.InvalidInput)
}
