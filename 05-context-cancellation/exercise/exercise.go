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
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
