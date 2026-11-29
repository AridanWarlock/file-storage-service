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
	query := domain.FileQuery{Sort: domain.FileSortName, Order: core.Asc, Filter: domain.FileQueryFilter{NameContains: "report"}}
	page, err := core.NewPage(defaultLimit, 0)
	require.NoError(t, err)
	db.EXPECT().ListFileMeta(mock.Anything, query, page).Return(nil, 42, nil).Once()
	out, err := New(db).ListFiles(t.Context(), Input{Query: query})
	require.NoError(t, err)
	require.EqualValues(t, 42, out.Total)
}

func TestListFilesRejectsExcessiveLimit(t *testing.T) {
	t.Parallel()
	limit := core.PageLimit(1001)
	_, err := New(NewMockPostgres(t)).ListFiles(t.Context(), Input{Query: domain.FileQuery{Sort: domain.FileSortName, Order: core.Asc}, Limit: &limit})
	require.ErrorIs(t, err, errs.InvalidInput)
}
