package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var once sync.Once
	var calls atomic.Int64

	init := func() {
		calls.Add(1)
		fmt.Println("init running (will print only once)")
	}

	var wg sync.WaitGroup
	for i := range 5 {
		wg.Go(func() {
			once.Do(init)
			fmt.Printf("goroutine %d past once.Do\n", i)
		})
	}
	wg.Wait()

	fmt.Printf("init was called %d time(s)\n", calls.Load())
}
