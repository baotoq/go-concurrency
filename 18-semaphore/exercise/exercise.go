// Package exercise: implement Semaphore.
//
// Semaphore caps concurrent access to a resource. NewSemaphore(n)
// gives n permits. Acquire blocks until one is free; Release
// returns one. TryAcquire is non-blocking.
//
// Hint: a chan struct{} of capacity n. Send = Acquire. Receive
// = Release. TryAcquire is `select { case sem <- struct{}{}: ... default: ... }`.
package exercise

type Semaphore struct {
	// TODO: implement
}

func NewSemaphore(n int) *Semaphore {
	// TODO: implement
	_ = n
	return &Semaphore{}
}

func (s *Semaphore) Acquire() {
	// TODO: implement
}

func (s *Semaphore) Release() {
	// TODO: implement
}

func (s *Semaphore) TryAcquire() bool {
	// TODO: implement
	return false
}
