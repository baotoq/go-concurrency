package main

import (
	"fmt"
	"time"
)

type limiter struct {
	bucket chan struct{}
	done   chan struct{}
}

func newLimiter(rate int, per time.Duration) *limiter {
	l := &limiter{
		bucket: make(chan struct{}, rate),
		done:   make(chan struct{}),
	}
	for range rate {
		l.bucket <- struct{}{}
	}
	go func() {
		t := time.NewTicker(per / time.Duration(rate))
		defer t.Stop()
		for {
			select {
			case <-l.done:
				return
			case <-t.C:
				select {
				case l.bucket <- struct{}{}:
				default:
				}
			}
		}
	}()
	return l
}

func (l *limiter) allow() bool {
	select {
	case <-l.bucket:
		return true
	default:
		return false
	}
}

func (l *limiter) stop() { close(l.done) }

func main() {
	l := newLimiter(5, time.Second)
	defer l.stop()

	allowed, denied := 0, 0
	for i := range 12 {
		if l.allow() {
			allowed++
			fmt.Printf("req %2d: allowed\n", i)
		} else {
			denied++
			fmt.Printf("req %2d: denied\n", i)
		}
	}
	fmt.Printf("\nburst: %d allowed, %d denied\n", allowed, denied)

	fmt.Println("\nwaiting 1s for refill...")
	time.Sleep(1100 * time.Millisecond)

	allowed = 0
	for i := range 10 {
		if l.allow() {
			allowed++
			fmt.Printf("req %2d: allowed\n", i)
		}
	}
	fmt.Printf("\nafter refill: %d allowed\n", allowed)
}
