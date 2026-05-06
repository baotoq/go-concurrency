// Package exercise: implement Run.
//
// Run executes work(i) for i=0..n-1 concurrently and returns
// only after every call has finished.
//
// Hint: use one goroutine per i and sync.WaitGroup to wait.
package exercise

func Run(n int, work func(i int)) {
	// TODO: implement
	_ = n
	_ = work
}
