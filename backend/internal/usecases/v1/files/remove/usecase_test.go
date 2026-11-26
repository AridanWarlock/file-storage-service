package remove

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"filestorage/internal/domain"
	"filestorage/pkg/errs"
)

func TestDeleteFilesReportsMissingBatch(t *testing.T) {
	t.Parallel()
	db := NewMockPostgres(t)
	ids := []domain.FileID{1, 2}
	db.EXPECT().DeleteFiles(mock.Anything, ids).Return(errs.NotFound).Once()
	require.ErrorIs(t, New(db).DeleteFiles(t.Context(), Input{IDs: ids}), errs.NotFound)
}

func TestDeleteFilesRejectsInvalidIDsBeforeStorage(t *testing.T) {
	t.Parallel()
	db := NewMockPostgres(t)
	require.ErrorIs(t, New(db).DeleteFiles(t.Context(), Input{IDs: []domain.FileID{1, 0}}), errs.InvalidInput)
}
