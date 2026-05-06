// Package exercise: implement Lazy.
//
// Lazy memoizes a value: the first Get runs init and stores the
// result; later Gets return the cached value. Init runs exactly
// once, even under concurrent Gets.
//
// Hint: hold a sync.Once and the cached value as fields. In Get,
// `once.Do(func() { l.val = init() })` then return l.val.
package exercise

type Lazy[T any] struct {
	// TODO: implement
}

func NewLazy[T any](init func() T) *Lazy[T] {
	// TODO: implement
	_ = init
	return &Lazy[T]{}
}

func (l *Lazy[T]) Get() T {
	// TODO: implement
	var zero T
	return zero
}
