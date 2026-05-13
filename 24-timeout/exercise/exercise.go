// Package exercise: implement WithTimeout.
//
// WithTimeout runs fn in a goroutine and returns its result if it
// finishes before d elapses. Otherwise it returns the zero value
// and ErrTimeout.
//
// Hint: launch fn in a goroutine that sends to a BUFFERED chan of
// capacity 1 (so the goroutine never blocks if we time out first).
// Use select between <-out and <-time.After(d).
package exercise

import (
	"errors"
	"time"
)

var ErrTimeout = errors.New("timeout")

func WithTimeout[T any](d time.Duration, fn func() T) (T, error) {
	// TODO: implement
	_ = d
	_ = fn
	var zero T
	return zero, ErrTimeout
}
