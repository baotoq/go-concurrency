package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	for i := range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(time.Duration(50-i*10) * time.Millisecond)
			fmt.Printf("task %d done\n", i)
		}()
	}
	wg.Wait()
	fmt.Println("all tasks finished")
}
