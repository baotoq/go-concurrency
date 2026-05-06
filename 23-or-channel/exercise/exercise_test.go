package exercise

import (
	"testing"
	"time"
)

func sigAfter(d time.Duration) <-chan struct{} {
	c := make(chan struct{})
	go func() { time.Sleep(d); close(c) }()
	return c
}

func TestOr_zeroInputs(t *testing.T) {
	// Arrange + Act
	out := Or()

	// Assert: should be nil (which blocks forever — the only sensible "or of nothing")
	if out != nil {
		t.Error("Or() should return nil")
	}
}

func TestOr_singleInput(t *testing.T) {
	// Arrange
	in := make(chan struct{})

	// Act
	out := Or(in)

	// Assert: closing in should be observable on out
	close(in)
	select {
	case <-out:
		// ok
	case <-time.After(100 * time.Millisecond):
		t.Error("Or(single) did not propagate close")
	}
}

func TestOr_firstCloseWins(t *testing.T) {
	// Arrange: 4 signals at staggered times
	start := time.Now()
	out := Or(
		sigAfter(500*time.Millisecond),
		sigAfter(100*time.Millisecond),
		sigAfter(300*time.Millisecond),
		sigAfter(700*time.Millisecond),
	)

	// Act
	<-out
	elapsed := time.Since(start)

	// Assert: should fire when the FIRST one closes (~100ms), not the last
	if elapsed > 250*time.Millisecond {
		t.Errorf("Or returned after %v, expected ~100ms (first close)", elapsed)
	}
}

func TestOr_alreadyClosedFiresImmediately(t *testing.T) {
	// Arrange
	closed := make(chan struct{})
	close(closed)
	never := make(chan struct{})

	// Act + Assert
	out := Or(never, closed, never)
	select {
	case <-out:
		// ok
	case <-time.After(100 * time.Millisecond):
		t.Error("Or did not fire when one input was already closed")
	}
}
