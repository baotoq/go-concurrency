package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	const goroutines, perGoroutine = 100, 1000

	var n atomic.Int64
	var wg sync.WaitGroup
	for range goroutines {
		wg.Go(func() {
			for range perGoroutine {
				n.Add(1)
			}
		})
	}
	wg.Wait()

	fmt.Printf("counter: %d (want %d)\n", n.Load(), goroutines*perGoroutine)
}
