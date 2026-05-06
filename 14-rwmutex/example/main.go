package main

import (
	"fmt"
	"sync"
	"time"
)

type config struct {
	mu   sync.RWMutex
	vals map[string]string
}

func (c *config) get(k string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	time.Sleep(5 * time.Millisecond) // pretend reads are non-trivial
	return c.vals[k]
}

func (c *config) set(k, v string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.vals[k] = v
}

func main() {
	c := &config{vals: map[string]string{"region": "us-east", "tier": "free"}}

	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() {
			fmt.Printf("reader %d sees region=%s\n", i, c.get("region"))
		})
	}

	wg.Go(func() {
		c.set("region", "eu-west")
	})

	wg.Wait()
	fmt.Printf("final region=%s\n", c.get("region"))
}
