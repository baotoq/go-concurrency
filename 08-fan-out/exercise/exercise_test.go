package exercise

import (
	"reflect"
	"sort"
	"sync/atomic"
	"testing"
	"time"
)

func TestFanOut_processesAllInputs(t *testing.T) {
	// Arrange
	const n = 100
	in := make(chan int)
	go func() {
		defer close(in)
		for i := range n {
			in <- i
		}
	}()

	// Act
	var got []int
	for v := range FanOut(in, 4, func(x int) int { return x * 2 }) {
		got = append(got, v)
	}
	sort.Ints(got)

	// Assert
	want := make([]int, n)
	for i := range n {
		want[i] = i * 2
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFanOut_runsConcurrently(t *testing.T) {
	// Arrange
	const n = 8
	in := make(chan int)
	go func() {
		defer close(in)
		for i := range n {
			in <- i
		}
	}()

	var maxConcurrent int32
	var current int32
	work := func(x int) int {
		c := atomic.AddInt32(&current, 1)
		for {
			m := atomic.LoadInt32(&maxConcurrent)
			if c <= m || atomic.CompareAndSwapInt32(&maxConcurrent, m, c) {
				break
			}
		}
		time.Sleep(50 * time.Millisecond)
		atomic.AddInt32(&current, -1)
		return x
	}

	// Act
	start := time.Now()
	for range FanOut(in, 4, work) {
	}
	elapsed := time.Since(start)

	// Assert
	if maxConcurrent < 2 {
		t.Errorf("expected concurrent execution, max parallel = %d", maxConcurrent)
	}
	if elapsed > 200*time.Millisecond {
		t.Errorf("too slow (%v), looks serial", elapsed)
	}
}

func TestFanOut_closesOutputWhenInputCloses(t *testing.T) {
	// Arrange
	in := make(chan int)
	close(in)

	// Act
	out := FanOut(in, 3, func(x int) int { return x })
	_, ok := <-out

	// Assert
	if ok {
		t.Error("output should be closed when input is closed")
	}
}
