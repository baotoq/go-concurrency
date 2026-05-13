package exercise

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestLimiter_initialBurstAllowsRateCalls(t *testing.T) {
	// Arrange
	l := NewLimiter(5, time.Second)
	defer l.Stop()

	// Act
	allowed := 0
	for range 10 {
		if l.Allow() {
			allowed++
		}
	}

	// Assert
	if allowed != 5 {
		t.Errorf("got %d allowed, want 5 (initial burst capacity)", allowed)
	}
}

func TestLimiter_refillsOverTime(t *testing.T) {
	// Arrange: drain the bucket
	l := NewLimiter(4, 200*time.Millisecond)
	defer l.Stop()
	for l.Allow() {
	}

	// Act: wait a full period and try again
	time.Sleep(250 * time.Millisecond)

	allowed := 0
	for range 10 {
		if l.Allow() {
			allowed++
		}
	}

	// Assert: should have refilled close to the full burst
	if allowed < 3 || allowed > 5 {
		t.Errorf("got %d allowed after refill, want ~4", allowed)
	}
}

func TestLimiter_concurrentAllowIsSafe(t *testing.T) {
	// Arrange
	l := NewLimiter(100, time.Second)
	defer l.Stop()
	var allowed atomic.Int64

	// Act
	done := make(chan struct{})
	for range 20 {
		go func() {
			for range 20 {
				if l.Allow() {
					allowed.Add(1)
				}
			}
			done <- struct{}{}
		}()
	}
	for range 20 {
		<-done
	}

	// Assert: with 20×20=400 attempts and 100 initial tokens, we should
	// see exactly 100 (no more, possibly slightly more if refill kicked in)
	got := allowed.Load()
	if got < 100 || got > 105 {
		t.Errorf("got %d allowed, want ~100 (initial burst)", got)
	}
}

func TestLimiter_stopReleasesRefillGoroutine(t *testing.T) {
	// Arrange
	l := NewLimiter(10, time.Millisecond)

	// Act: stopping should not panic / deadlock
	l.Stop()
}
