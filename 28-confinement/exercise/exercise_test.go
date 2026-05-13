package exercise

import (
	"sync"
	"testing"
)

func TestCounter_singleGoroutineIncAndValue(t *testing.T) {
	// Arrange
	c := NewCounter()
	defer c.Close()

	// Act
	for range 100 {
		c.Inc()
	}

	// Assert
	if got := c.Value(); got != 100 {
		t.Errorf("got %d, want 100", got)
	}
}

func TestCounter_concurrentIncIsSafe(t *testing.T) {
	// Arrange
	c := NewCounter()
	defer c.Close()

	// Act: 100 goroutines × 100 increments
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				c.Inc()
			}
		}()
	}
	wg.Wait()

	// Assert
	if got := c.Value(); got != 10000 {
		t.Errorf("got %d, want 10000", got)
	}
}

func TestCounter_concurrentReadersAreConsistent(t *testing.T) {
	// Arrange
	c := NewCounter()
	defer c.Close()
	for range 50 {
		c.Inc()
	}

	// Act: 20 concurrent readers
	var wg sync.WaitGroup
	results := make([]int, 20)
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = c.Value()
		}()
	}
	wg.Wait()

	// Assert: every reader sees the same value (no writes happening)
	for i, v := range results {
		if v != 50 {
			t.Errorf("results[%d] = %d, want 50", i, v)
		}
	}
}

func TestCounter_closeReleasesOwner(t *testing.T) {
	// Arrange + Act
	c := NewCounter()
	c.Inc()
	c.Close()

	// Assert: re-closing is undefined per the contract; we just verify
	// the first close doesn't panic or deadlock.
}
