// Package exercise: implement FanOut.
//
// FanOut launches n worker goroutines that all read from in.
// Each worker calls work(v) and sends the result on the output
// channel. The output closes once every worker has exited.
//
// Hint: sync.WaitGroup. Close the output from a goroutine that
// waits on the WaitGroup, not from any individual worker.
package exercise

import "sync"

func FanOut(in <-chan int, n int, work func(int) int) <-chan int {
	out := make(chan int)

	var wg sync.WaitGroup

	for range n {
		wg.Go(func() {
			for v := range in {
				out <- work(v)
			}
		})
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
