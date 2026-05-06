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
	// TODO: implement
	_ = ctx
	_ = period
	out := make(chan struct{})
	close(out)
	return out
}
