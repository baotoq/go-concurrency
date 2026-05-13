package solution

import (
	"errors"
	"time"
)

var ErrTimeout = errors.New("timeout")

func WithTimeout[T any](d time.Duration, fn func() T) (T, error) {
	out := make(chan T, 1) // buffered: goroutine never blocks on send
	go func() { out <- fn() }()
	select {
	case v := <-out:
		return v, nil
	case <-time.After(d):
		var zero T
		return zero, ErrTimeout
	}
}
