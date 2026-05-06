// Package exercise: implement Echo.
//
// Echo reads strings from in, uppercases them, and writes them
// to the returned channel. When in closes, the output channel
// must close too.
//
// Hint: launch a goroutine that ranges over in.
package exercise

import "strings"

func Echo(in <-chan string) <-chan string {
	out := make(chan string)

	go func() {
		defer close(out)
		for s := range in {
			out <- strings.ToUpper(s)
		}
	}()

	return out
}
