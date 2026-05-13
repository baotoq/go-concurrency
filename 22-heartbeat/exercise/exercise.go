// Package exercise: implement Heartbeat.
//
// Heartbeat returns a channel that receives a pulse every period.
// The channel closes when ctx is cancelled. If no consumer is
// reading when a pulse fires, the pulse is DROPPED (the heartbeater
// must not block).
//
// Hint: a goroutine with a time.NewTicker and a `for { select { ... } }`.
// Use `defer ticker.Stop()`. To drop pulses, wrap the send in another
// `select` with a `default` case.
package exercise

import (
	"context"
	"time"
)

func Heartbeat(ctx context.Context, period time.Duration) <-chan struct{} {
	out := make(chan struct{})
	go func() {
		defer close(out)

		t := time.NewTicker(period)
		defer t.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				select {
				case out <- struct{}{}:
				default:
				}
			}
		}
	}()
	return out
}
