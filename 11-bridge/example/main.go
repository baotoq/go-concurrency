package main

import "fmt"

func main() {
	meta := make(chan (<-chan int))
	go func() {
		defer close(meta)
		for i := range 3 {
			meta <- gen(i*10+1, i*10+2, i*10+3)
		}
	}()

	for v := range bridge(meta) {
		fmt.Println(v)
	}
}

func gen(items ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, v := range items {
			out <- v
		}
	}()
	return out
}

func bridge(chans <-chan <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for c := range chans {
			for v := range c {
				out <- v
			}
		}
	}()
	return out
}
