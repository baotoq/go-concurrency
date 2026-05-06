package main

import "fmt"

func main() {
	for v := range from(1, 2, 3, 4, 5) {
		fmt.Println(v)
	}
}

func from[T any](items ...T) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for _, v := range items {
			out <- v
		}
	}()
	return out
}
