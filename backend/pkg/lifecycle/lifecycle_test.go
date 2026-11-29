package lifecycle

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRunWaitsForPeerAfterServiceExits(t *testing.T) {
	t.Parallel()
	failure := errors.New("listen failed")
	for _, tc := range []struct {
		name string
		err  error
	}{
		{name: "error", err: failure},
		{name: "clean exit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			started := make(chan struct{})
			stopped := make(chan error, 1)

			err := Run(ctx, func(context.Context) error {
				<-started
				return tc.err
			}, func(ctx context.Context) error {
				close(started)
				<-ctx.Done()
				stopped <- ctx.Err()
				return nil
			})

			require.ErrorIs(t, err, tc.err)
			select {
			case err := <-stopped:
				require.ErrorIs(t, err, context.Canceled)
			default:
				t.Fatal("Run returned before the other service stopped")
			}
		})
	}
}
