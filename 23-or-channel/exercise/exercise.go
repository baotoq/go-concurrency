// Package exercise: implement Or.
//
// Or returns a single channel that closes the moment ANY of the
// input channels closes.
//
// Hint: handle len 0 → nil and len 1 → channels[0] directly.
// For len ≥ 2, spawn a goroutine that selects across the first
// two/three channels plus a recursive Or over the tail (passing
// in your own orDone so the recursion can unwind cleanly).
package exercise

func Or(channels ...<-chan struct{}) <-chan struct{} {
	// TODO: implement
	out := make(chan struct{})
	close(out)
	return out
}
