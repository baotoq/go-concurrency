// Package exercise: implement ParallelMap.
//
// ParallelMap applies fn to each element of items concurrently
// and returns a slice of results in the same order.
//
// Hint: pre-allocate the result slice. Each goroutine writes to
// its own index — no mutex needed because each slot is owned
// by exactly one goroutine.
package exercise

func ParallelMap[T, U any](items []T, fn func(T) U) []U {
	// TODO: implement
	_ = items
	_ = fn
	return nil
}
