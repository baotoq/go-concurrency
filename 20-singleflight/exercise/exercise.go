// Package exercise: implement Group.
//
// Group deduplicates concurrent calls by key. While one fn is
// in flight for a key, other Do calls with the same key wait
// and receive the same result. Different keys run independently.
//
// Hint: a sync.Mutex around a map[K]*call, where call holds a
// sync.WaitGroup, the result, and the error. First caller
// inserts the call entry, runs fn, signals Done, then deletes.
package exercise

import (
	"sync"
)

type call[V any] struct {
	wg  sync.WaitGroup
	val V
	err error
}

type Group[K comparable, V any] struct {
	mu    sync.Mutex
	calls map[K]*call[V]
}

func (g *Group[K, V]) Do(key K, fn func() (V, error)) (V, error) {
	g.mu.Lock()
	if g.calls == nil {
		g.calls = map[K]*call[V]{}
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
