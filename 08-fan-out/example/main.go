package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	in := make(chan int)
	go func() {
		defer close(in)
		for i := 1; i <= 6; i++ {
			in <- i
		}
	}()

	out := make(chan string)
	var wg sync.WaitGroup
	for w := range 3 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for v := range in {
				time.Sleep(10 * time.Millisecond)
				out <- fmt.Sprintf("worker-%d processed %d", id, v)
			}
		}(w)
	}
	go func() {
		wg.Wait()
		close(out)
	}()

	for s := range out {
		fmt.Println(s)
	}
}
