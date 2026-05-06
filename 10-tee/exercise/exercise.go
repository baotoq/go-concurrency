// Package exercise: implement Tee.
//
// Tee returns two channels that each receive every value from in.
// Both outputs close when in closes.
//
// Hint: copy out1, out2 into local vars a, b. Inside an inner
// loop of length 2, select on `a <- v` and `b <- v`, and set
// the matched variable to nil so the next iteration only
// targets the other channel.
package exercise

func Tee[T any](in <-chan T) (<-chan T, <-chan T) {
	// TODO: implement
	out1 := make(chan T)
	out2 := make(chan T)
	close(out1)
	close(out2)
	return out1, out2
}
