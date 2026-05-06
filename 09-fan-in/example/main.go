package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	a := producer("a", 50)
	b := producer("b", 30)

	out := make(chan string)
	var wg sync.WaitGroup
	forward := func(c <-chan string) {
		defer wg.Done()
		for v := range c {
			out <- v
		}
	}
	wg.Add(2)
	go forward(a)
	go forward(b)
	go func() { wg.Wait(); close(out) }()

	for v := range out {
		fmt.Println(v)
	}
}

func producer(label string, period time.Duration) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for i := range 3 {
			time.Sleep(period * time.Millisecond)
			out <- fmt.Sprintf("%s-%d", label, i)
		}
	}()
	return out
}
