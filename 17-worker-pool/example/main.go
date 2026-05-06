package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type pool struct {
	jobs chan func()
	wg   sync.WaitGroup
}

func newPool(n int) *pool {
	p := &pool{jobs: make(chan func())}
	for range n {
		p.wg.Go(func() {
			for j := range p.jobs {
				j()
			}
		})
	}
	return p
}

func (p *pool) submit(job func()) { p.jobs <- job }
func (p *pool) stop()             { close(p.jobs); p.wg.Wait() }

func main() {
	p := newPool(3)
	var done atomic.Int64

	for i := range 10 {
		p.submit(func() {
			time.Sleep(20 * time.Millisecond)
			fmt.Printf("job %d done\n", i)
			done.Add(1)
		})
	}
	p.stop()

	fmt.Printf("total: %d jobs ran\n", done.Load())
}
