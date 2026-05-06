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
	sem chan struct{}
}

func NewSemaphore(n int) *Semaphore {
	return &Semaphore{sem: make(chan struct{}, n)}
}

func (s *Semaphore) Acquire() {
	s.sem <- struct{}{}
}

func (s *Semaphore) Release() {
	<-s.sem
}

func (s *Semaphore) TryAcquire() bool {
	select {
	case s.sem <- struct{}{}:
		return true
	default:
		return false
	}
}
