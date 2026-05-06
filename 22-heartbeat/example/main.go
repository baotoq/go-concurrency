package main

import (
	"context"
	"fmt"
	"time"
)

func heartbeat(ctx context.Context, period time.Duration) <-chan struct{} {
	out := make(chan struct{})
	go func() {
		defer close(out)
		t := time.NewTicker(period)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				select {
				case out <- struct{}{}:
				default:
				}
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()

	hb := heartbeat(ctx, 100*time.Millisecond)
	count := 0
	for range hb {
		count++
		fmt.Printf("pulse %d\n", count)
	}
	fmt.Printf("heartbeat closed after %d pulses\n", count)
}
