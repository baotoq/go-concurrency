package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	const cap = 3
	sem := make(chan struct{}, cap)

	var inFlight, peak atomic.Int32
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() {
			sem <- struct{}{} // acquire
			defer func() { <-sem }()

			c := inFlight.Add(1)
			for {
				p := peak.Load()
				if c <= p || peak.CompareAndSwap(p, c) {
					break
				}
			}
			time.Sleep(50 * time.Millisecond)
			inFlight.Add(-1)
			fmt.Printf("task %d done (in-flight peak so far: %d)\n", i, peak.Load())
		})
	}
	wg.Wait()
	fmt.Printf("max simultaneous: %d (cap was %d)\n", peak.Load(), cap)
}
