package exercise

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSemaphore_capsConcurrency(t *testing.T) {
	// Arrange
	const n = 3
	s := NewSemaphore(n)
	var inFlight, peak int32

	// Act
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Acquire()
			defer s.Release()

			c := atomic.AddInt32(&inFlight, 1)
			for {
				p := atomic.LoadInt32(&peak)
				if c <= p || atomic.CompareAndSwapInt32(&peak, p, c) {
					break
				}
			}
			time.Sleep(20 * time.Millisecond)
			atomic.AddInt32(&inFlight, -1)
		}()
	}
	wg.Wait()

	// Assert
	if peak > int32(n) {
		t.Errorf("peak in-flight = %d, exceeds cap %d", peak, n)
	}
	if peak < 2 {
		t.Errorf("peak in-flight = %d, expected real parallelism", peak)
	}
}

func TestSemaphore_releaseAllowsAcquire(t *testing.T) {
	// Arrange
	s := NewSemaphore(1)
	s.Acquire()

	// Act + Assert: with the only permit held, TryAcquire must fail
	if s.TryAcquire() {
		t.Error("TryAcquire returned true when no permits available")
	}

	// Release and try again
	s.Release()
	if !s.TryAcquire() {
		t.Error("TryAcquire returned false after Release")
	}
}

func TestSemaphore_tryAcquireImmediate(t *testing.T) {
	// Arrange
	s := NewSemaphore(2)

	// Act + Assert: two TryAcquire should succeed; third must fail
	if !s.TryAcquire() {
		t.Error("first TryAcquire failed")
	}
	if !s.TryAcquire() {
		t.Error("second TryAcquire failed")
	}
	if s.TryAcquire() {
		t.Error("third TryAcquire should have failed")
	}
}
