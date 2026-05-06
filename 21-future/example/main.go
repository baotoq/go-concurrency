package main

import (
	"fmt"
	"time"
)

type future[T any] struct {
	done chan struct{}
	val  T
}

func goFuture[T any](fn func() T) *future[T] {
	f := &future[T]{done: make(chan struct{})}
	go func() {
		defer close(f.done)
		f.val = fn()
	}()
	return f
}

func (f *future[T]) wait() T {
	<-f.done
	return f.val
}

func main() {
	start := time.Now()

	a := goFuture(func() int {
		time.Sleep(100 * time.Millisecond)
		return 1
	})
	b := goFuture(func() int {
		time.Sleep(150 * time.Millisecond)
		return 2
	})

	fmt.Printf("returned futures at %v\n", time.Since(start))
	fmt.Printf("a + b = %d (waited until %v)\n", a.wait()+b.wait(), time.Since(start))
}
