package worker

import (
	"context"
	"io"
	"testing"
	"time"

	"filestorage/pkg/logger"
)

type taskFunc func(context.Context) error

func (f taskFunc) Run(ctx context.Context) error { return f(ctx) }

func TestParentCancellationStopsActiveTask(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	started := make(chan struct{})
	finished := make(chan struct{})
	task := taskFunc(func(ctx context.Context) error {
		close(started)
		<-ctx.Done()
		close(finished)
		return ctx.Err()
	})
	wait := New(task, time.Second, logger.NewWriter(io.Discard)).Start(ctx)
	defer func() {
		cancel()
		wait()
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("task did not start")
	}
	cancel()
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("parent cancellation did not reach task")
	}
}
