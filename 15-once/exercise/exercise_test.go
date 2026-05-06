package exercise

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestLazy_returnsValue(t *testing.T) {
	// Arrange
	l := NewLazy(func() int { return 42 })

	// Act + Assert
	if got := l.Get(); got != 42 {
		t.Errorf("got %d, want 42", got)
	}
}

func TestLazy_initCalledOnce(t *testing.T) {
	// Arrange
	var calls atomic.Int64
	l := NewLazy(func() int {
		calls.Add(1)
		return 7
	})

	// Act
	for range 5 {
		_ = l.Get()
	}

	// Assert
	if got := calls.Load(); got != 1 {
		t.Errorf("init called %d times, want 1", got)
	}
}

func TestLazy_concurrentInitOnlyOnce(t *testing.T) {
	// Arrange
	var calls atomic.Int64
	l := NewLazy(func() string {
		calls.Add(1)
		return "ready"
	})

	// Act
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = l.Get()
		}()
	}
	wg.Wait()

	// Assert
	if got := calls.Load(); got != 1 {
		t.Errorf("init called %d times, want 1", got)
	}
}
