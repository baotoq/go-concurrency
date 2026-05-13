// Package exercise: implement Supervise.
//
// Supervise calls work(ctx) in a loop. Each time work returns,
// if ctx is still active, Supervise calls it again. When ctx is
// cancelled, Supervise stops and returns the total number of
// work invocations.
//
// Hint: a `for ctx.Err() == nil { count++; work(ctx) }` is the
// whole thing. The worker is expected to respect ctx — Supervise
// does not enforce a timeout.
package exercise

import "context"

func Supervise(ctx context.Context, work func(ctx context.Context)) int {
	// TODO: implement
	_ = ctx
	_ = work
	return 0
}
