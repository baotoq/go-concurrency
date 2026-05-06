package solution

import "sync"

func ParallelMap[T, U any](items []T, fn func(T) U) []U {
	out := make([]U, len(items))
	var wg sync.WaitGroup
	for i, v := range items {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = fn(v)
		}()
	}
	wg.Wait()
	return out
}
