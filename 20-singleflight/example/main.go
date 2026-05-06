package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type call[V any] struct {
	wg  sync.WaitGroup
	val V
	err error
}

type group[K comparable, V any] struct {
	mu    sync.Mutex
	calls map[K]*call[V]
}

func (g *group[K, V]) do(key K, fn func() (V, error)) (V, error) {
	g.mu.Lock()
	if g.calls == nil {
		g.calls = make(map[K]*call[V])
	}
	if c, ok := g.calls[key]; ok {
		g.mu.Unlock()
		c.wg.Wait()
		return c.val, c.err
	}
	c := &call[V]{}
	c.wg.Add(1)
	g.calls[key] = c
	g.mu.Unlock()

	c.val, c.err = fn()
	c.wg.Done()

	g.mu.Lock()
	delete(g.calls, key)
	g.mu.Unlock()

	return c.val, c.err
}

func main() {
	var g group[string, string]
	var calls atomic.Int64

	loadOnce := func() (string, error) {
		calls.Add(1)
		time.Sleep(100 * time.Millisecond)
		return "result", nil
	}

	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() {
			v, _ := g.do("user:42", loadOnce)
			fmt.Printf("caller %d got %q\n", i, v)
		})
	}
	wg.Wait()

	fmt.Printf("loadOnce was called %d time(s)\n", calls.Load())
}
