// Package exercise: implement Race.
//
// Race returns the first value received from a or b.
// It does not drain the losing channel.
package exercise

func Race(a, b <-chan int) int {
	select {
	case i := <-a:
		return i

	case v := <-b:
		return v
	}
}
