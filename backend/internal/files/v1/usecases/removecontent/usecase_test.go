package removecontent

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"filestorage/pkg/errs"
)

func TestRemoveContentRequiresStorageIDAndLeaseToken(t *testing.T) {
	t.Parallel()
	usecase := New(NewMockPostgres(t), NewMockStorage(t))
	require.ErrorIs(t, usecase.RemoveContent(t.Context(), Input{StorageID: uuid.New()}), errs.InvalidInput)
	require.ErrorIs(t, usecase.RemoveContent(t.Context(), Input{LeaseToken: uuid.New()}), errs.InvalidInput)
}
