// Package exercise: implement Counter.
//
// Counter is a thread-safe integer counter.
//
// Hint: embed a sync.Mutex (or hold one as a field). Always pair
// Lock with `defer Unlock`.
package exercise

type Counter struct {
	// TODO: implement
}

func (c *Counter) Inc() {
	// TODO: implement
}

func (c *Counter) Value() int {
	// TODO: implement
	return 0
}
