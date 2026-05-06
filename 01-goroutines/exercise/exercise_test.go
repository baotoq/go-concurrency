package exercise

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRun_callsAllN(t *testing.T) {
	// Arrange
	const n = 100
	var seen sync.Map

	// Act
	Run(n, func(i int) {
		seen.Store(i, true)
	})

	// Assert
	for i := 0; i < n; i++ {
		if _, ok := seen.Load(i); !ok {
			t.Fatalf("missing index %d", i)
		}
	}
}

func TestRun_runsConcurrently(t *testing.T) {
	// Arrange
	const n = 10
	const sleep = 50 * time.Millisecond
	var maxSeen int32
	var current int32

	// Act
	start := time.Now()
	Run(n, func(_ int) {
		c := atomic.AddInt32(&current, 1)
		for {
			m := atomic.LoadInt32(&maxSeen)
			if c <= m || atomic.CompareAndSwapInt32(&maxSeen, m, c) {
				break
			}
		}
		time.Sleep(sleep)
		atomic.AddInt32(&current, -1)
	})
	elapsed := time.Since(start)

	// Assert
	if maxSeen < 2 {
		t.Errorf("expected concurrent execution, max parallel = %d", maxSeen)
	}
	if elapsed > time.Duration(n)*sleep/2 {
		t.Errorf("too slow (%v), looks serial", elapsed)
	}
}
