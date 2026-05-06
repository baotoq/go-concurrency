// Package exercise: implement Cache.
//
// Cache is a thread-safe key-value store. Get is a read operation
// (allow concurrent readers); Set is exclusive.
//
// Hint: hold a sync.RWMutex and a map[K]V. RLock for Get,
// Lock for Set.
package exercise

type Cache[K comparable, V any] struct {
	// TODO: implement
}

func New[K comparable, V any]() *Cache[K, V] {
	// TODO: implement
	return &Cache[K, V]{}
}

func (c *Cache[K, V]) Get(key K) (V, bool) {
	// TODO: implement
	var zero V
	return zero, false
}

func (c *Cache[K, V]) Set(key K, val V) {
	// TODO: implement
}
