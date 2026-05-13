package exercise

import (
	"errors"
	"testing"
	"time"
)

func TestWithTimeout_returnsValueWhenFast(t *testing.T) {
	// Arrange + Act
	v, err := WithTimeout(100*time.Millisecond, func() int {
		return 42
	})

	// Assert
	if err != nil {
		t.Errorf("got err %v, want nil", err)
	}
	if v != 42 {
		t.Errorf("got %d, want 42", v)
	}
}

func TestWithTimeout_returnsErrTimeoutWhenSlow(t *testing.T) {
	// Arrange + Act
	_, err := WithTimeout(50*time.Millisecond, func() int {
		time.Sleep(200 * time.Millisecond)
		return 1
	})

	// Assert
	if !errors.Is(err, ErrTimeout) {
		t.Errorf("got %v, want ErrTimeout", err)
	}
}

func TestWithTimeout_returnsBeforeDuration(t *testing.T) {
	// Arrange + Act
	start := time.Now()
	_, _ = WithTimeout(500*time.Millisecond, func() string {
		return "fast"
	})
	elapsed := time.Since(start)

	// Assert: should return near-immediately, not wait the full duration
	if elapsed > 100*time.Millisecond {
		t.Errorf("WithTimeout blocked %v, expected near-immediate return", elapsed)
	}
}

func TestWithTimeout_slowGoroutineDoesNotBlockCaller(t *testing.T) {
	// Arrange + Act: fn that takes longer than the timeout
	start := time.Now()
	_, err := WithTimeout(30*time.Millisecond, func() int {
		time.Sleep(300 * time.Millisecond)
		return 99
	})
	elapsed := time.Since(start)

	// Assert
	if !errors.Is(err, ErrTimeout) {
		t.Errorf("got %v, want ErrTimeout", err)
	}
	if elapsed > 150*time.Millisecond {
		t.Errorf("caller blocked %v, expected ~30ms (timeout, not fn completion)", elapsed)
	}
}
