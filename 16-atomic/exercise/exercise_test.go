package exercise

import (
	"sync"
	"testing"
)

func TestAtomicCounter_initialZero(t *testing.T) {
	// Arrange
	var c AtomicCounter

	// Act + Assert
	if got := c.Value(); got != 0 {
		t.Errorf("got %d, want 0", got)
	}
}

func TestAtomicCounter_inc(t *testing.T) {
	// Arrange
	var c AtomicCounter

	// Act
	for range 5 {
		c.Inc()
	}

	// Assert
	if got := c.Value(); got != 5 {
		t.Errorf("got %d, want 5", got)
	}
}

func TestAtomicCounter_concurrentInc(t *testing.T) {
	// Arrange
	const goroutines, per = 100, 1000
	var c AtomicCounter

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
	want := int64(goroutines * per)
	if got := c.Value(); got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func BenchmarkAtomicCounter_Inc(b *testing.B) {
	var c AtomicCounter
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			c.Inc()
		}
	})
}
