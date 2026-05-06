// Package exercise: implement Group.
//
// Group runs goroutines via Go(fn). Wait returns the first
// non-nil error returned by any fn. WithContext returns a Group
// whose context is cancelled the moment the first error fires —
// other in-flight goroutines should observe ctx.Done() and bail.
//
// Hint: combine sync.WaitGroup, sync.Once, and context.WithCancel.
package exercise

import "context"

type Group struct {
	// TODO: implement
}

func WithContext(ctx context.Context) (*Group, context.Context) {
	// TODO: implement
	return &Group{}, ctx
}

func (g *Group) Go(fn func() error) {
	// TODO: implement
	_ = fn
}

func (g *Group) Wait() error {
	// TODO: implement
	return nil
}
