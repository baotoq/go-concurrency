// Package exercise: implement Square.
//
// Square reads ints from in, squares each one, and sends the
// result to the returned channel. The output closes when in closes.
//
// Hint: same shape as Echo from lesson 02 — factory + goroutine + range.
package exercise

func Square(in <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for i := range in {
			out <- i * i
		}
	}()

	return out
}
