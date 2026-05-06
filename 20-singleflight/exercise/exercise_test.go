package exercise

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGroup_concurrentSameKeyRunsOnce(t *testing.T) {
	// Arrange
	var g Group[string, int]
	var calls atomic.Int64

	// Act
	var wg sync.WaitGroup
	results := make([]int, 100)
	for i := range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, _ := g.Do("k", func() (int, error) {
				calls.Add(1)
				time.Sleep(50 * time.Millisecond)
				return 42, nil
			})
			results[i] = v
		}()
	}
	wg.Wait()

	// Assert
	if calls.Load() != 1 {
		t.Errorf("fn called %d times, want 1", calls.Load())
	}
	for i, v := range results {
		if v != 42 {
			t.Errorf("results[%d] = %d, want 42", i, v)
		}
	}
}

func TestGroup_differentKeysRunIndependently(t *testing.T) {
	// Arrange
	var g Group[string, int]
	var calls atomic.Int64

	// Act
	var wg sync.WaitGroup
	for i := range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = g.Do(string(rune('a'+i)), func() (int, error) {
				calls.Add(1)
				time.Sleep(20 * time.Millisecond)
				return i, nil
			})
		}()
	}
	wg.Wait()

	// Assert
	if calls.Load() != 5 {
		t.Errorf("fn called %d times, want 5 (one per distinct key)", calls.Load())
	}
}

func TestGroup_errorPropagated(t *testing.T) {
	// Arrange
	var g Group[string, int]
	want := errors.New("boom")

	// Act
	_, err := g.Do("k", func() (int, error) {
		return 0, want
	})

	// Assert
	if !errors.Is(err, want) {
		t.Errorf("got %v, want %v", err, want)
	}
}

func TestGroup_secondCallAfterFirstFinishes(t *testing.T) {
	// Arrange
	var g Group[string, int]
	var calls atomic.Int64

	fn := func() (int, error) {
		calls.Add(1)
		return 1, nil
	}

	// Act: two sequential calls, not concurrent — fn should run twice
	_, _ = g.Do("k", fn)
	_, _ = g.Do("k", fn)

	// Assert
	if calls.Load() != 2 {
		t.Errorf("fn called %d times, want 2 (sequential calls should not dedupe)", calls.Load())
	}
}
