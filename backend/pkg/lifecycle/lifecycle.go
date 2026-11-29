package lifecycle

import (
	"context"
	"errors"
	"sync"
)

// Run cancels the other services when any service exits and waits for all of them.
func Run(ctx context.Context, services ...func(context.Context) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var group sync.WaitGroup
	failures := make([]error, len(services))
	for i, service := range services {
		group.Go(func() {
			failures[i] = service(ctx)
			cancel()
		})
	}
	group.Wait()
	return errors.Join(failures...)
}
