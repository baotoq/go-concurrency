// Package exercise: implement Merge.
//
// Merge forwards every value from every input channel onto a
// single output channel. The output closes once every input is
// closed and drained.
//
// Hint: one goroutine per input, each ranges over its channel
// and forwards. A sync.WaitGroup closes the output when all
// forwarders exit.
package exercise

import "sync"

func Merge[T any](ins ...<-chan T) <-chan T {
	out := make(chan T)

	var wg sync.WaitGroup

	for _, i := range ins {
		wg.Go(func() {
			for v := range i {
				out <- v
			}
		})
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
