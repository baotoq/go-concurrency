// Package exercise: implement Group.
//
// Group runs goroutines via Go(fn). Wait returns the first
// non-nil error returned by any fn. WithContext returns a Group
// whose context is cancelled the moment the first error fires —
// other in-flight goroutines should observe ctx.Done() and bail.
//
// Hint: combine sync.WaitGroup, sync.Once, and context.WithCancel.
package exercise

import (
	"context"
	"sync"
)

type Group struct {
	one    sync.Once
	wg     sync.WaitGroup
	err    error
	cancel context.CancelFunc
}

func WithContext(ctx context.Context) (*Group, context.Context) {
	ctx, c := context.WithCancel(ctx)
	return &Group{cancel: c}, ctx
}

func (g *Group) Go(fn func() error) {
	g.wg.Go(func() {
		err := fn()
		if err != nil {
			g.one.Do(func() {
				g.err = err
				if g.cancel != nil {
					g.cancel()
				}
			})
		}
	})
}

func (g *Group) Wait() error {
	defer g.cancel()
	g.wg.Wait()
	return g.err
}
