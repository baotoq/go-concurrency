package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	work(ctx)
}

func work(ctx context.Context) {
	tick := time.NewTicker(30 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("cancelled:", ctx.Err())
			return
		case t := <-tick.C:
			fmt.Println("tick at", t.Format("15:04:05.000"))
		}
	}
}
