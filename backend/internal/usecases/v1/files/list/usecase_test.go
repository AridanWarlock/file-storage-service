package list

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
	"filestorage/pkg/errs"
)

func TestListFilesAppliesDefaultLimit(t *testing.T) {
	t.Parallel()
	db := NewMockPostgres(t)
	filter := domain.FileQuery{Sort: domain.SortFileName, NameContains: "report"}
	db.EXPECT().ListFiles(mock.Anything, filter, defaultLimit).Return(nil, nil).Once()
	_, err := New(db).ListFiles(t.Context(), Input{Filter: filter})
	require.NoError(t, err)
}

func TestListFilesRejectsExcessiveLimit(t *testing.T) {
	t.Parallel()
	limit := core.PageLimit(1001)
	_, err := New(NewMockPostgres(t)).ListFiles(t.Context(), Input{Limit: &limit})
	require.ErrorIs(t, err, errs.InvalidInput)
}
