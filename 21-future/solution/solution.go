package solution

type Future[T any] struct {
	done chan struct{}
	val  T
}

func GoFuture[T any](fn func() T) *Future[T] {
	f := &Future[T]{done: make(chan struct{})}
	go func() {
		defer close(f.done)
		f.val = fn()
	}()
	return f
}

func (f *Future[T]) Wait() T {
	<-f.done
	return f.val
}
