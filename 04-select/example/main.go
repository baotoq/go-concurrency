package main

import (
	"fmt"
	"time"
)

func main() {
	a := make(chan string)
	b := make(chan string)

	go func() { time.Sleep(80 * time.Millisecond); a <- "from a" }()
	go func() { time.Sleep(30 * time.Millisecond); b <- "from b" }()

	select {
	case v := <-a:
		fmt.Println("a won:", v)
	case v := <-b:
		fmt.Println("b won:", v)
	case <-time.After(200 * time.Millisecond):
		fmt.Println("timeout")
	}
}
