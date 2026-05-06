package solution

import "sync"

func FanOut(in <-chan int, n int, work func(int) int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			for v := range in {
				out <- work(v)
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
