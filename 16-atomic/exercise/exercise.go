// Package exercise: implement AtomicCounter.
//
// AtomicCounter is a thread-safe int64 counter backed by
// sync/atomic operations (no mutex needed).
//
// Hint: hold an atomic.Int64 field. Inc → Add(1); Value → Load.
package exercise

type AtomicCounter struct {
	// TODO: implement
}

func (c *AtomicCounter) Inc() {
	// TODO: implement
}

func (c *AtomicCounter) Value() int64 {
	// TODO: implement
	return 0
}
