package main

import "fmt"

func main() {
	ch := make(chan int, 3) // capacity 3

	// Three sends without a receiver — none blocks.
	ch <- 1
	ch <- 2
	ch <- 3
	fmt.Printf("len=%d cap=%d\n", len(ch), cap(ch))

	close(ch)
	for v := range ch {
		fmt.Println("got", v)
	}
}
