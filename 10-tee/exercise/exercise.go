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

	go func() {
		defer close(out1)
		defer close(out2)

		for v := range in {
			a, b := out1, out2
			for range 2 {
				select {
				case a <- v:
					a = nil
				case b <- v:
					b = nil
				}
			}
		}
	}()

	return out1, out2
}
