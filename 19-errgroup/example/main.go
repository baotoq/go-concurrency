package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type group struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup
	once   sync.Once
	err    error
}

func withContext(ctx context.Context) (*group, context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	return &group{cancel: cancel}, ctx
}

func (g *group) Go(fn func() error) {
	g.wg.Go(func() {
		if err := fn(); err != nil {
			g.once.Do(func() {
				g.err = err
				g.cancel()
			})
		}
	})
}

func (g *group) Wait() error {
	g.wg.Wait()
	g.cancel()
	return g.err
}

func main() {
	g, ctx := withContext(context.Background())

	g.Go(func() error {
		select {
		case <-time.After(50 * time.Millisecond):
			return errors.New("task A failed")
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	g.Go(func() error {
		select {
		case <-time.After(time.Second):
			fmt.Println("task B finished")
			return nil
		case <-ctx.Done():
			fmt.Println("task B cancelled by sibling failure")
			return ctx.Err()
		}
	})

	fmt.Println("Wait err:", g.Wait())
}
