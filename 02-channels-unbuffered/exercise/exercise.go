// Package exercise: implement Echo.
//
// Echo reads strings from in, uppercases them, and writes them
// to the returned channel. When in closes, the output channel
// must close too.
//
// Hint: launch a goroutine that ranges over in.
package exercise

func Echo(in <-chan string) <-chan string {
	// TODO: implement
	out := make(chan string)
	close(out) // stub: returns a closed channel so tests fail with clear assertion
	return out
}
