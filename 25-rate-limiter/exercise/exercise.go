// Package exercise: implement Limiter (token bucket).
//
// NewLimiter(rate, per) admits up to `rate` calls per `per`, with
// a burst capacity of `rate`. Bucket starts full.
//
// Allow() consumes a token if one is available (returns true), else
// returns false immediately (non-blocking).
//
// Stop() ends the refill goroutine.
//
// Hint: a buffered chan struct{} of capacity rate IS the bucket. A
// refill goroutine sends a token every per/rate using a Ticker, with
// a select+default so a full bucket drops the refill instead of
// blocking. Allow is a non-blocking receive (select with default).
package exercise

import "time"

type Limiter struct {
	// TODO: implement
}

func NewLimiter(rate int, per time.Duration) *Limiter {
	// TODO: implement
	_ = rate
	_ = per
	return &Limiter{}
}

func (l *Limiter) Allow() bool {
	// TODO: implement
	return false
}

func (l *Limiter) Stop() {
	// TODO: implement
}
