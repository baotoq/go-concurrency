// Package exercise: implement Breaker (circuit breaker).
//
// Breaker has three logical states:
//
//   - closed:  calls flow through; consecutive failures are counted.
//              At `threshold` consecutive failures, open.
//   - open:    calls return ErrOpen without invoking fn, until
//              `cooldown` has elapsed since opening.
//   - half-open: after cooldown, the next call is a PROBE — invoke fn.
//              Success → closed, failures=0. Failure → open, restart cooldown.
//
// Hint: a sync.Mutex protects state + failures + openedAt. Hold the
// lock to read state and decide what to do, RELEASE the lock to run
// fn (so concurrent calls aren't serialized), then re-acquire to
// update state based on the result.
package exercise

import (
	"errors"
	"time"
)

var ErrOpen = errors.New("circuit open")

type Breaker struct {
	// TODO: implement
}

func NewBreaker(threshold int, cooldown time.Duration) *Breaker {
	// TODO: implement
	_ = threshold
	_ = cooldown
	return &Breaker{}
}

func (b *Breaker) Call(fn func() error) error {
	// TODO: implement
	_ = fn
	return nil
}
