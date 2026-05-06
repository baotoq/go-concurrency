package main

import "fmt"

func main() {
	// gen → square → take 5 → print
	nums := gen(1, 2, 3, 4, 5)
	for v := range square(nums) {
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

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			out <- v * v
		}
	}()
	return out
}
