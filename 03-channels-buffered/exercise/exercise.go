// Package exercise: implement Batch.
//
// Batch reads items from in and emits them as slices of length size.
// The final batch may be shorter if in closes mid-batch.
// The output channel closes when in closes.
package exercise

func Batch[T any](in <-chan T, size int) <-chan []T {
	// TODO: implement
	out := make(chan []T)
	close(out)
	return out
}
