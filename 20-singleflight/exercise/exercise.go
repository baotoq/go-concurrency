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

type Group[K comparable, V any] struct {
	// TODO: implement
}

func (g *Group[K, V]) Do(key K, fn func() (V, error)) (V, error) {
	// TODO: implement
	var zero V
	return zero, nil
}
