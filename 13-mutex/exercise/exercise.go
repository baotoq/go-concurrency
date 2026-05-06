// Package exercise: implement Counter.
//
// Counter is a thread-safe integer counter.
//
// Hint: embed a sync.Mutex (or hold one as a field). Always pair
// Lock with `defer Unlock`.
package exercise

import "sync"

type Counter struct {
	mu sync.Mutex
	i  int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.i++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.i
}
