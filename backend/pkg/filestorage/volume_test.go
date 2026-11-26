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

func TestPublishAndRemoveAreRetryable(t *testing.T) {
	t.Parallel()
	v := openTestVolume(t)
	id := uuid.New()

	content, err := v.Stage(t.Context(), id, strings.NewReader("content"), 7)
	require.NoError(t, err)
	require.Equal(t, Content{Size: 7, MIMEType: "text/plain; charset=utf-8"}, content)
	_, err = v.Open(id)
	require.ErrorIs(t, err, errs.NotFound)
	_, err = v.Stage(t.Context(), id, strings.NewReader("other"), 7)
	require.ErrorIs(t, err, os.ErrExist)

	require.NoError(t, v.Publish(id))
	require.NoError(t, v.Publish(id))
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

func TestRemovalCleansPartialStage(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		body io.Reader
		err  error
	}{
		{name: "over limit", body: strings.NewReader(strings.Repeat("a", 1025)), err: errs.TooLarge},
		{
			name: "stream error",
			body: io.MultiReader(strings.NewReader(strings.Repeat("a", 512)), iotest.ErrReader(io.ErrUnexpectedEOF)),
			err:  io.ErrUnexpectedEOF,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			v, id := openTestVolume(t), uuid.New()
			_, err := v.Stage(t.Context(), id, tc.body, 1024)
			require.ErrorIs(t, err, tc.err)
			require.NoError(t, v.Remove(id))
			require.ErrorIs(t, v.Publish(id), os.ErrNotExist)
		})
	}
}

func openTestVolume(t *testing.T) *Volume {
	t.Helper()
	v, err := NewVolume(Config{Directory: t.TempDir()})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, v.Close()) })
	return v
}
