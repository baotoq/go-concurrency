package exercise

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestFuture_returnsValue(t *testing.T) {
	// Arrange
	f := GoFuture(func() int { return 42 })

	// Act + Assert
	if got := f.Wait(); got != 42 {
		t.Errorf("got %d, want 42", got)
	}
}

func TestFuture_runsConcurrently(t *testing.T) {
	// Arrange
	const delay = 100 * time.Millisecond

	// Act
	start := time.Now()
	a := GoFuture(func() int { time.Sleep(delay); return 1 })
	b := GoFuture(func() int { time.Sleep(delay); return 2 })
	sum := a.Wait() + b.Wait()
	elapsed := time.Since(start)

	// Assert
	if sum != 3 {
		t.Errorf("got %d, want 3", sum)
	}
	if elapsed > delay*3/2 {
		t.Errorf("two futures took %v, expected ~%v (concurrent)", elapsed, delay)
	}
}

func TestFuture_multipleWaitsReturnSame(t *testing.T) {
	// Arrange
	var calls atomic.Int64
	f := GoFuture(func() int {
		calls.Add(1)
		return 7
	})

	// Act + Assert: 100 concurrent waiters
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got := f.Wait(); got != 7 {
				t.Errorf("got %d, want 7", got)
			}
		}()
	}
	wg.Wait()

	if calls.Load() != 1 {
		t.Errorf("fn called %d times, want 1", calls.Load())
	}
}
