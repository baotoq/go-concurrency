package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"
)

func supervise(ctx context.Context, work func(ctx context.Context)) int {
	n := 0
	for ctx.Err() == nil {
		n++
		work(ctx)
	}
	return n
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	flaky := func(ctx context.Context) {
		// pretends to be a worker that sometimes exits early
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(rand.IntN(50)) * time.Millisecond):
			// exit early — supervisor will restart us
		}
	}

	n := supervise(ctx, flaky)
	fmt.Printf("worker was invoked %d times before ctx was cancelled\n", n)
}
