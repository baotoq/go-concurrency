package main

import "fmt"

func main() {
	ch := make(chan int) // unbuffered → synchronous

	go func() {
		fmt.Println("sender: about to send")
		ch <- 42 // blocks until main receives
		fmt.Println("sender: send complete")
	}()

	v := <-ch // blocks until sender sends
	fmt.Println("receiver: got", v)
}
