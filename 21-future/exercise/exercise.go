// Package exercise: implement Future.
//
// Future memoizes the result of a goroutine. GoFuture(fn)
// starts fn in a goroutine and returns immediately. Wait blocks
// until the result is ready, then returns it.
//
// Hint: a chan struct{} as a readiness signal. Worker writes
// f.val then closes the channel. Wait does <-f.done then
// returns f.val.
package exercise

type Future[T any] struct {
	// TODO: implement
}

func GoFuture[T any](fn func() T) *Future[T] {
	// TODO: implement
	_ = fn
	return &Future[T]{}
}

func (f *Future[T]) Wait() T {
	// TODO: implement
	var zero T
	return zero
}
