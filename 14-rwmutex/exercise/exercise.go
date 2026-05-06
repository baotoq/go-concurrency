// Package exercise: implement Cache.
//
// Cache is a thread-safe key-value store. Get is a read operation
// (allow concurrent readers); Set is exclusive.
//
// Hint: hold a sync.RWMutex and a map[K]V. RLock for Get,
// Lock for Set.
package exercise

import "sync"

type Cache[K comparable, V any] struct {
	store map[K]V
	mu    sync.RWMutex
}

func New[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{store: map[K]V{}}
}

func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	v, ok := c.store[key]

	return v, ok
}

func (c *Cache[K, V]) Set(key K, val V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store[key] = val
}
