package main

import "fmt"

func main() {
	in := make(chan int)
	go func() {
		defer close(in)
		for i := 1; i <= 3; i++ {
			in <- i
		}
	}()

	out1, out2 := tee(in)

	done := make(chan struct{}, 2)
	go func() {
		for v := range out1 {
			fmt.Println("logger:", v)
		}
		done <- struct{}{}
	}()
	go func() {
		for v := range out2 {
			fmt.Println("processor:", v*v)
		}
		done <- struct{}{}
	}()
	<-done
	<-done
}

func tee(in <-chan int) (<-chan int, <-chan int) {
	out1 := make(chan int)
	out2 := make(chan int)
	go func() {
		defer close(out1)
		defer close(out2)
		for v := range in {
			a, b := out1, out2
			for range 2 {
				select {
				case a <- v:
					a = nil
				case b <- v:
					b = nil
				}
			}
		}
	}()
	return out1, out2
}
