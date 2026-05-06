// Package exercise: implement WaitOrCancel.
//
// WaitOrCancel blocks until either:
//   - d elapses (returns nil)
//   - ctx is cancelled (returns ctx.Err())
package exercise

import (
	"context"
	"time"
)

func WaitOrCancel(ctx context.Context, d time.Duration) error {
	// TODO: implement
	_ = ctx
	_ = d
	return nil
}
