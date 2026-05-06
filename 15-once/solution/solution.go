package solution

import "sync"

type Lazy[T any] struct {
	once sync.Once
	init func() T
	val  T
}

func NewLazy[T any](init func() T) *Lazy[T] {
	return &Lazy[T]{init: init}
}

func (l *Lazy[T]) Get() T {
	l.once.Do(func() {
		l.val = l.init()
	})
	return l.val
}
