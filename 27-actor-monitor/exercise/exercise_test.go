package exercise

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestSupervise_callsOnceIfWorkRespectsCtx(t *testing.T) {
	// Arrange
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	// Act: a well-behaved worker blocks until ctx is done
	n := Supervise(ctx, func(ctx context.Context) {
		<-ctx.Done()
	})

	// Assert
	if n != 1 {
		t.Errorf("got %d invocations, want 1 (worker respected ctx)", n)
	}
}

func TestSupervise_restartsOnEarlyExit(t *testing.T) {
	// Arrange
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	// Act: a worker that exits immediately should be restarted many times
	n := Supervise(ctx, func(ctx context.Context) {
		// exit immediately
	})

	// Assert
	if n < 10 {
		t.Errorf("got %d invocations, want many (immediate-exit worker)", n)
	}
}

func TestSupervise_stopsWhenCtxCancelled(t *testing.T) {
	// Arrange
	ctx, cancel := context.WithCancel(context.Background())

	// Act
	var calls atomic.Int64
	done := make(chan int)
	go func() {
		done <- Supervise(ctx, func(ctx context.Context) {
			calls.Add(1)
			<-ctx.Done()
		})
	}()

	time.Sleep(20 * time.Millisecond)
	cancel()

	// Assert: Supervise must return promptly
	select {
	case n := <-done:
		if n != 1 {
			t.Errorf("got %d invocations, want 1", n)
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("Supervise did not return after ctx cancel")
	}
}
