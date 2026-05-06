// Package exercise: implement Run.
//
// Run executes work(i) for i=0..n-1 concurrently and returns
// only after every call has finished.
//
// Hint: use one goroutine per i and sync.WaitGroup to wait.
package exercise

import "sync"

func Run(n int, work func(i int)) {
	var wg sync.WaitGroup

	for i := range n {
		wg.Go(func() {
			work(i)
		})
	}

	wg.Wait()
}
