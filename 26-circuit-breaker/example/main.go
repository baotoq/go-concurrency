package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

var errOpen = errors.New("circuit open")

type state int

const (
	closed state = iota
	open
)

type breaker struct {
	mu        sync.Mutex
	state     state
	failures  int
	threshold int
	cooldown  time.Duration
	openedAt  time.Time
}

func newBreaker(threshold int, cooldown time.Duration) *breaker {
	return &breaker{threshold: threshold, cooldown: cooldown}
}

func (b *breaker) call(fn func() error) error {
	b.mu.Lock()
	if b.state == open {
		if time.Since(b.openedAt) < b.cooldown {
			b.mu.Unlock()
			return errOpen
		}
		// cooldown elapsed → probe (half-open). Stay marked as open
		// so concurrent callers above still see open until we settle.
	}
	b.mu.Unlock()

	err := fn()

	b.mu.Lock()
	defer b.mu.Unlock()
	if err != nil {
		b.failures++
		if b.failures >= b.threshold {
			b.state = open
			b.openedAt = time.Now()
		}
		return err
	}
	b.failures = 0
	b.state = closed
	return nil
}

func main() {
	b := newBreaker(3, 200*time.Millisecond)

	flaky := func() error { return errors.New("downstream down") }
	healthy := func() error { return nil }

	for i := range 6 {
		err := b.call(flaky)
		fmt.Printf("call %d: err=%v\n", i, err)
	}

	fmt.Println("\nwaiting cooldown...")
	time.Sleep(250 * time.Millisecond)

	fmt.Printf("probe: err=%v (recovers if healthy)\n", b.call(healthy))
	fmt.Printf("next:  err=%v\n", b.call(healthy))
}
