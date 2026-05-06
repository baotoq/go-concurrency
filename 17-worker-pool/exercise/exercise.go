// Package exercise: implement Pool.
//
// Pool is a fixed-size worker pool. NewPool starts n workers
// that consume jobs submitted via Submit. Stop closes the input
// and waits for all in-flight jobs to finish.
//
// Hint: hold a chan func() and a sync.WaitGroup. Workers range
// over the channel; Submit sends; Stop closes the channel and
// waits.
package exercise

type Pool struct {
	// TODO: implement
}

func NewPool(n int) *Pool {
	// TODO: implement
	_ = n
	return &Pool{}
}

func (p *Pool) Submit(job func()) {
	// TODO: implement
	_ = job
}

func (p *Pool) Stop() {
	// TODO: implement
}
