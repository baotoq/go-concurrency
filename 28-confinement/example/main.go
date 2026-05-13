package main

import (
	"fmt"
	"sync"
)

type counter struct {
	incCh chan struct{}
	getCh chan chan int
	done  chan struct{}
}

func newCounter() *counter {
	c := &counter{
		incCh: make(chan struct{}),
		getCh: make(chan chan int),
		done:  make(chan struct{}),
	}
	go func() {
		n := 0
		for {
			select {
			case <-c.incCh:
				n++
			case reply := <-c.getCh:
				reply <- n
			case <-c.done:
				return
			}
		}
	}()
	return c
}

func (c *counter) inc() { c.incCh <- struct{}{} }
func (c *counter) value() int {
	reply := make(chan int, 1)
	c.getCh <- reply
	return <-reply
}
func (c *counter) close() { close(c.done) }

func main() {
	c := newCounter()
	defer c.close()

	var wg sync.WaitGroup
	for range 1000 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.inc()
		}()
	}
	wg.Wait()
	fmt.Println("counter value:", c.value())
}
