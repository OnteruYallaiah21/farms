package testhelpers

import "context"

type ImmediateTx struct{}

func (ImmediateTx) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}
