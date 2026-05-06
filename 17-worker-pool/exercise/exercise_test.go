package exercise

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestPool_runsAllSubmittedJobs(t *testing.T) {
	// Arrange
	p := NewPool(4)
	var done atomic.Int64

	// Act
	for range 100 {
		p.Submit(func() { done.Add(1) })
	}
	p.Stop()

	// Assert
	if got := done.Load(); got != 100 {
		t.Errorf("ran %d jobs, want 100", got)
	}
}

func TestPool_respectsConcurrencyCap(t *testing.T) {
	// Arrange
	const n = 4
	p := NewPool(n)
	var maxConcurrent, current int32

	// Act
	for range 50 {
		p.Submit(func() {
			c := atomic.AddInt32(&current, 1)
			for {
				m := atomic.LoadInt32(&maxConcurrent)
				if c <= m || atomic.CompareAndSwapInt32(&maxConcurrent, m, c) {
					break
				}
			}
			time.Sleep(10 * time.Millisecond)
			atomic.AddInt32(&current, -1)
		})
	}
	p.Stop()

	// Assert
	if maxConcurrent > int32(n) {
		t.Errorf("max concurrent = %d, exceeds pool size %d", maxConcurrent, n)
	}
	if maxConcurrent < 2 {
		t.Errorf("max concurrent = %d, expected real parallelism", maxConcurrent)
	}
}

func TestPool_stopWaitsForInFlight(t *testing.T) {
	// Arrange
	p := NewPool(2)
	var done atomic.Int64

	// Act
	for range 5 {
		p.Submit(func() {
			time.Sleep(20 * time.Millisecond)
			done.Add(1)
		})
	}
	p.Stop()

	// Assert: Stop must not return until all 5 jobs finished
	if got := done.Load(); got != 5 {
		t.Errorf("Stop returned with only %d/5 jobs done", got)
	}
}
