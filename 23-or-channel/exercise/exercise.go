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
	out := make(chan struct{})

	l := len(channels)
	switch l {
	case 0:
		return nil
	case 1:
		return channels[0]
	}

	go func() {
		defer close(out)
		switch l {
		case 2:
			select {
			case <-channels[0]:
			case <-channels[1]:
			}
		default:
			select {
			case <-channels[0]:
			case <-channels[1]:
			case <-channels[2]:
			case <-Or(append(channels[3:], out)...):
			}
		}
	}()
	return out
}
