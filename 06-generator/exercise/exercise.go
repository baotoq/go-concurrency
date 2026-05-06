// Package exercise: implement From.
//
// From returns a channel that yields each item in order and
// closes when done.
//
// Hint: launch a goroutine, range over items, defer close.
package exercise

func From[T any](items ...T) <-chan T {
	// TODO: implement
	out := make(chan T)
	close(out) // stub: returns a closed channel so tests fail with clear assertion
	return out
}
