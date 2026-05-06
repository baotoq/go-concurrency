package exercise

import (
	"sync"
	"testing"
)

func TestCounter_initialZero(t *testing.T) {
	// Arrange
	var c Counter

	// Act + Assert
	if got := c.Value(); got != 0 {
		t.Errorf("got %d, want 0", got)
	}
}

func TestCounter_inc(t *testing.T) {
	// Arrange
	var c Counter

	// Act
	for range 5 {
		c.Inc()
	}

	// Assert
	if got := c.Value(); got != 5 {
		t.Errorf("got %d, want 5", got)
	}
}

func TestCounter_concurrentInc(t *testing.T) {
	// Arrange
	const goroutines, per = 100, 1000
	var c Counter

	// Act
	var wg sync.WaitGroup
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range per {
				c.Inc()
			}
		}()
	}
	wg.Wait()

	// Assert
	want := goroutines * per
	if got := c.Value(); got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
