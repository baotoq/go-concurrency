package main

import (
	"errors"
	"fmt"
	"time"
)

var errTimeout = errors.New("timeout")

func withTimeout[T any](d time.Duration, fn func() T) (T, error) {
	out := make(chan T, 1)
	go func() { out <- fn() }()
	select {
	case v := <-out:
		return v, nil
	case <-time.After(d):
		var zero T
		return zero, errTimeout
	}
}

func main() {
	fast := func() string {
		time.Sleep(20 * time.Millisecond)
		return "fast result"
	}
	slow := func() string {
		time.Sleep(300 * time.Millisecond)
		return "slow result"
	}

	v, err := withTimeout(100*time.Millisecond, fast)
	fmt.Printf("fast: %q, err=%v\n", v, err)

	v, err = withTimeout(100*time.Millisecond, slow)
	fmt.Printf("slow: %q, err=%v\n", v, err)
}
