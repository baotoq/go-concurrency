package exercise

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestWaitOrCancel_durationElapses(t *testing.T) {
	// Arrange
	ctx := context.Background()

	// Act
	start := time.Now()
	err := WaitOrCancel(ctx, 50*time.Millisecond)
	elapsed := time.Since(start)

	// Assert
	if err != nil {
		t.Errorf("got err %v, want nil", err)
	}
	if elapsed < 50*time.Millisecond {
		t.Errorf("returned too early: %v", elapsed)
	}
}

func TestWaitOrCancel_cancelled(t *testing.T) {
	// Arrange
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()

	// Act
	start := time.Now()
	err := WaitOrCancel(ctx, time.Second)
	elapsed := time.Since(start)

	// Assert
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got err %v, want context.Canceled", err)
	}
	if elapsed > 200*time.Millisecond {
		t.Errorf("returned too late after cancel: %v", elapsed)
	}
}

func TestWaitOrCancel_alreadyCancelled(t *testing.T) {
	// Arrange
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// Act
	err := WaitOrCancel(ctx, time.Second)

	// Assert
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got err %v, want context.Canceled", err)
	}
}

func TestWaitOrCancel_deadlineExceeded(t *testing.T) {
	// Arrange
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	// Act
	err := WaitOrCancel(ctx, time.Second)

	// Assert
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got err %v, want context.DeadlineExceeded", err)
	}
}
