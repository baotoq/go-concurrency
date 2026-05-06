package main

import (
	"fmt"
	"sync"
)

type counter struct {
	mu sync.Mutex
	n  int
}

func (c *counter) inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

func (c *counter) value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

func main() {
	const goroutines, perGoroutine = 100, 1000

	var c counter
	var wg sync.WaitGroup
	for range goroutines {
		wg.Go(func() {
			for range perGoroutine {
				c.inc()
			}
		})
	}
	wg.Wait()

	fmt.Printf("counter: %d (want %d)\n", c.value(), goroutines*perGoroutine)
}
