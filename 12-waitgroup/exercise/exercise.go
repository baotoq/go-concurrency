// Package exercise: implement ParallelMap.
//
// ParallelMap applies fn to each element of items concurrently
// and returns a slice of results in the same order.
//
// Hint: pre-allocate the result slice. Each goroutine writes to
// its own index — no mutex needed because each slot is owned
// by exactly one goroutine.
package exercise

import "sync"

func ParallelMap[T, U any](items []T, fn func(T) U) []U {
	var wg sync.WaitGroup
	results := make([]U, len(items))

	for i, v := range items {
		wg.Go(func() {
			results[i] = fn(v)
		})
	}

	wg.Wait()

	return results
}
