package exercise

import (
	"errors"
	"testing"
	"time"
)

var errBoom = errors.New("boom")

func TestBreaker_closedAllowsCalls(t *testing.T) {
	// Arrange
	b := NewBreaker(3, time.Second)
	calls := 0

	// Act
	for range 5 {
		_ = b.Call(func() error { calls++; return nil })
	}

	// Assert
	if calls != 5 {
		t.Errorf("got %d calls, want 5 (breaker should be closed)", calls)
	}
}

func TestBreaker_opensAfterThresholdFailures(t *testing.T) {
	// Arrange
	b := NewBreaker(3, time.Second)

	// Act: 3 failures should open the breaker
	for range 3 {
		_ = b.Call(func() error { return errBoom })
	}

	// Assert: next call must short-circuit
	calls := 0
	err := b.Call(func() error { calls++; return nil })
	if !errors.Is(err, ErrOpen) {
		t.Errorf("got %v, want ErrOpen", err)
	}
	if calls != 0 {
		t.Errorf("fn called %d times after open, want 0", calls)
	}
}

func TestBreaker_successResetsFailureCount(t *testing.T) {
	// Arrange
	b := NewBreaker(3, time.Second)

	// Act: 2 fails, 1 success, 2 more fails — should still be closed (only 2 consecutive)
	_ = b.Call(func() error { return errBoom })
	_ = b.Call(func() error { return errBoom })
	_ = b.Call(func() error { return nil })
	_ = b.Call(func() error { return errBoom })
	_ = b.Call(func() error { return errBoom })

	// Assert: next call should still go through (closed, 2 consecutive fails < threshold 3)
	calls := 0
	_ = b.Call(func() error { calls++; return nil })
	if calls != 1 {
		t.Errorf("fn called %d times, want 1 (breaker should still be closed)", calls)
	}
}

func TestBreaker_halfOpenProbeSucceeds(t *testing.T) {
	// Arrange
	b := NewBreaker(2, 50*time.Millisecond)
	for range 2 {
		_ = b.Call(func() error { return errBoom })
	}

	// Act: wait cooldown, then a successful probe
	time.Sleep(80 * time.Millisecond)
	probeCalls := 0
	err := b.Call(func() error { probeCalls++; return nil })

	// Assert: probe ran AND breaker is closed again
	if err != nil {
		t.Errorf("probe err = %v, want nil", err)
	}
	if probeCalls != 1 {
		t.Errorf("probe fn called %d times, want 1", probeCalls)
	}
	// One more call should also go through
	postCalls := 0
	_ = b.Call(func() error { postCalls++; return nil })
	if postCalls != 1 {
		t.Errorf("post-recovery fn called %d times, want 1", postCalls)
	}
}

func TestBreaker_halfOpenProbeFailsReopens(t *testing.T) {
	// Arrange
	b := NewBreaker(2, 50*time.Millisecond)
	for range 2 {
		_ = b.Call(func() error { return errBoom })
	}
	time.Sleep(80 * time.Millisecond)

	// Act: probe fails
	_ = b.Call(func() error { return errBoom })

	// Assert: breaker is open again, next call short-circuits
	calls := 0
	err := b.Call(func() error { calls++; return nil })
	if !errors.Is(err, ErrOpen) {
		t.Errorf("got %v, want ErrOpen (probe failure should re-open)", err)
	}
	if calls != 0 {
		t.Errorf("fn called %d times after re-open, want 0", calls)
	}
}
