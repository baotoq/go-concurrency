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

import "sync"

type Pool struct {
	jobs chan func()
	wg   sync.WaitGroup
}

func NewPool(n int) *Pool {
	p := &Pool{jobs: make(chan func())}

	for range n {
		p.wg.Go(func() {
			for j := range p.jobs {
				j()
			}
		})
	}

	return p
}

func (p *Pool) Submit(job func()) {
	p.jobs <- job
}

func (p *Pool) Stop() {
	close(p.jobs)
	p.wg.Wait()
}
