package exercise

import (
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

func TestParallelMap_appliesFn(t *testing.T) {
	// Arrange
	items := []int{1, 2, 3, 4, 5}

	// Act
	got := ParallelMap(items, func(x int) int { return x * 2 })

	// Assert
	want := []int{2, 4, 6, 8, 10}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestParallelMap_preservesOrder(t *testing.T) {
	// Arrange
	items := []string{"a", "b", "c", "d"}

	// Act: introduce variable delay so a serial impl can't pass by accident
	got := ParallelMap(items, func(s string) string {
		time.Sleep(time.Duration(len(s)*10) * time.Millisecond)
		return s + s
	})

	// Assert
	want := []string{"aa", "bb", "cc", "dd"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestParallelMap_runsConcurrently(t *testing.T) {
	// Arrange
	const n = 8
	items := make([]int, n)
	var maxConcurrent, current int32

	// Act
	start := time.Now()
	_ = ParallelMap(items, func(_ int) int {
		c := atomic.AddInt32(&current, 1)
		for {
			m := atomic.LoadInt32(&maxConcurrent)
			if c <= m || atomic.CompareAndSwapInt32(&maxConcurrent, m, c) {
				break
			}
		}
		time.Sleep(50 * time.Millisecond)
		atomic.AddInt32(&current, -1)
		return 0
	})
	elapsed := time.Since(start)

	// Assert
	if maxConcurrent < 2 {
		t.Errorf("expected concurrent execution, max parallel = %d", maxConcurrent)
	}
	if elapsed > time.Duration(n)*50*time.Millisecond/2 {
		t.Errorf("too slow (%v), looks serial", elapsed)
	}
}

func TestParallelMap_emptyInput(t *testing.T) {
	// Arrange + Act
	got := ParallelMap[int, int](nil, func(x int) int { return x })

	// Assert
	if len(got) != 0 {
		t.Errorf("expected empty result, got %v", got)
	}
}
