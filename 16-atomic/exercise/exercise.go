// Package exercise: implement AtomicCounter.
//
// AtomicCounter is a thread-safe int64 counter backed by
// sync/atomic operations (no mutex needed).
//
// Hint: hold an atomic.Int64 field. Inc → Add(1); Value → Load.
package exercise

import (
	"sync/atomic"
)

type AtomicCounter struct {
	a atomic.Int64
}

func (c *AtomicCounter) Inc() {
	c.a.Add(1)
}

func (c *AtomicCounter) Value() int64 {
	return c.a.Load()
}
