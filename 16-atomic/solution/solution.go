package solution

import "sync/atomic"

type AtomicCounter struct {
	n atomic.Int64
}

func (c *AtomicCounter) Inc() {
	c.n.Add(1)
}

func (c *AtomicCounter) Value() int64 {
	return c.n.Load()
}
