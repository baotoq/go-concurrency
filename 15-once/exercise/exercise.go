// Package exercise: implement Lazy.
//
// Lazy memoizes a value: the first Get runs init and stores the
// result; later Gets return the cached value. Init runs exactly
// once, even under concurrent Gets.
//
// Hint: hold a sync.Once and the cached value as fields. In Get,
// `once.Do(func() { l.val = init() })` then return l.val.
package exercise

import "sync"

type Lazy[T any] struct {
	v    T
	init func() T
	once sync.Once
}

func NewLazy[T any](init func() T) *Lazy[T] {
	return &Lazy[T]{init: init}
}

func (l *Lazy[T]) Get() T {
	l.once.Do(func() { l.v = l.init() })
	return l.v
}
