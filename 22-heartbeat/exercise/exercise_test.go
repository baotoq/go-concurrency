package exercise

import (
	"context"
	"testing"
	"time"
)

func TestHeartbeat_emitsPulses(t *testing.T) {
	// Arrange
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()

	// Act
	hb := Heartbeat(ctx, 50*time.Millisecond)
	count := 0
	for range hb {
		count++
	}

	// Assert: ~5 pulses (allow generous slop for scheduler jitter)
	if count < 3 {
		t.Errorf("got %d pulses in 250ms with 50ms period, want at least 3", count)
	}
	if count > 10 {
		t.Errorf("got %d pulses, suspiciously many", count)
	}
}

func TestHeartbeat_closesOnCancel(t *testing.T) {
	// Arrange
	ctx, cancel := context.WithCancel(context.Background())
	hb := Heartbeat(ctx, 10*time.Millisecond)

	// Act: cancel and verify the channel closes promptly
	cancel()

	// Assert: range exits
	closed := make(chan struct{})
	go func() {
		for range hb {
		}
		close(closed)
	}()
	select {
	case <-closed:
		// ok
	case <-time.After(200 * time.Millisecond):
		t.Error("heartbeat channel did not close after ctx cancel")
	}
}

func TestHeartbeat_doesNotBlockHeartbeater(t *testing.T) {
	// Arrange: nobody is reading the heartbeat
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	// Act
	hb := Heartbeat(ctx, 10*time.Millisecond)

	// Wait for ctx timeout, then ensure the goroutine did exit (channel closes)
	closed := make(chan struct{})
	go func() {
		for range hb {
		}
		close(closed)
	}()

	// Assert
	select {
	case <-closed:
		// ok — heartbeater dropped pulses, eventually saw ctx.Done(), closed channel
	case <-time.After(500 * time.Millisecond):
		t.Error("heartbeater appears stuck (likely blocked on send with no consumer)")
	}
}
