package filestorage

import (
	"io"
	"os"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"filestorage/pkg/errs"
)

func TestWriteUnderUUIDAndRetryRemoval(t *testing.T) {
	t.Parallel()
	v := openTestVolume(t)
	id := uuid.New()

	require.NoError(t, v.Write(t.Context(), id, strings.NewReader("content"), 7))
	require.ErrorIs(t, v.Write(t.Context(), id, strings.NewReader("other"), 5), os.ErrExist)
	valid, err := v.Verify(id, 7)
	require.NoError(t, err)
	require.True(t, valid)

	file, err := v.Open(id)
	require.NoError(t, err)
	data, err := io.ReadAll(file)
	require.NoError(t, err)
	require.NoError(t, file.Close())
	require.Equal(t, "content", string(data))
	require.NoError(t, v.Remove(id))
	require.NoError(t, v.Remove(id))
	_, err = v.Open(id)
	require.ErrorIs(t, err, errs.NotFound)
}

func TestRemovalCleansPartialWrite(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		body io.Reader
		err  error
	}{
		{name: "over limit", body: strings.NewReader(strings.Repeat("a", 1025)), err: errs.InvalidInput},
		{
			name: "stream error",
			body: io.MultiReader(strings.NewReader(strings.Repeat("a", 512)), iotest.ErrReader(io.ErrUnexpectedEOF)),
			err:  io.ErrUnexpectedEOF,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			v, id := openTestVolume(t), uuid.New()
			err := v.Write(t.Context(), id, tc.body, 1024)
			require.ErrorIs(t, err, tc.err)
			require.NoError(t, v.Remove(id))
			valid, err := v.Verify(id, 1024)
			require.NoError(t, err)
			require.False(t, valid)
		})
	}
}

func openTestVolume(t *testing.T) *Storage {
	t.Helper()
	v, err := New(Config{Directory: t.TempDir()})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, v.Close()) })
	return v
}
