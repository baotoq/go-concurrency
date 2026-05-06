// Package exercise: implement Merge.
//
// Merge forwards every value from every input channel onto a
// single output channel. The output closes once every input is
// closed and drained.
//
// Hint: one goroutine per input, each ranges over its channel
// and forwards. A sync.WaitGroup closes the output when all
// forwarders exit.
package exercise

func Merge[T any](ins ...<-chan T) <-chan T {
	// TODO: implement
	out := make(chan T)
	close(out) // stub: returns a closed channel so tests fail with clear assertion
	return out
}
