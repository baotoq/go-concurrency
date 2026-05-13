// Package exercise: implement Counter via confinement.
//
// Counter is thread-safe but uses NO sync.Mutex and NO sync/atomic.
// Instead, exactly one goroutine owns the int. Inc and Value send
// messages on channels; the owning goroutine is the only one that
// reads or writes the counter.
//
// Hint: three channels — incCh (chan struct{}), getCh (chan chan int),
// done (chan struct{}). A goroutine ranges in a for-select: on incCh
// it bumps the local int; on getCh it sends the current value into
// the reply channel; on done it returns. Value() creates a reply
// channel, sends it on getCh, then reads the answer.
package exercise

type Counter struct {
	// TODO: implement
}

func NewCounter() *Counter {
	// TODO: implement
	return &Counter{}
}

func (c *Counter) Inc() {
	// TODO: implement
}

func (c *Counter) Value() int {
	// TODO: implement
	return 0
}

func (c *Counter) Close() {
	// TODO: implement
}
