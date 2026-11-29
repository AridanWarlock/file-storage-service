package tx

import "context"

type Manager interface {
	InTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
