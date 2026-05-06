// Package exercise: implement From.
//
// From returns a channel that yields each item in order and
// closes when done.
//
// Hint: launch a goroutine, range over items, defer close.
package exercise

func From[T any](items ...T) <-chan T {
	out := make(chan T)

	go func() {
		defer close(out)
		for _, v := range items {
			out <- v
		}
	}()

	return out
}
