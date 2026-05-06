// Package exercise: implement Bridge.
//
// Bridge flattens a channel-of-channels into a single channel.
// Each inner channel is drained in arrival order. The output
// closes when the outer channel closes AND the last inner
// channel is drained.
//
// Hint: a goroutine with two nested ranges — outer over chans,
// inner over each received channel.
package exercise

func Bridge[T any](chans <-chan <-chan T) <-chan T {
	// TODO: implement
	out := make(chan T)
	close(out) // stub: returns a closed channel so tests fail with clear assertion
	return out
}
