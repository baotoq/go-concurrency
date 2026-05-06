package exercise

import (
	"testing"
	"time"
)

func TestRace_aWins(t *testing.T) {
	// Arrange
	a := make(chan int, 1)
	b := make(chan int)
	a <- 7

	// Act
	got := Race(a, b)

	// Assert
	if got != 7 {
		t.Errorf("got %d, want 7", got)
	}
}

func TestRace_bWins(t *testing.T) {
	// Arrange
	a := make(chan int)
	b := make(chan int, 1)
	b <- 9

	// Act
	got := Race(a, b)

	// Assert
	if got != 9 {
		t.Errorf("got %d, want 9", got)
	}
}

func TestRace_doesNotDrainLoser(t *testing.T) {
	// Arrange
	a := make(chan int, 1)
	b := make(chan int, 1)
	a <- 1
	b <- 2

	// Act
	_ = Race(a, b)

	// Assert: exactly one value should still be sitting in a or b
	total := len(a) + len(b)
	if total != 1 {
		t.Errorf("expected exactly one value remaining, got total=%d (a=%d b=%d)", total, len(a), len(b))
	}
}

func TestRace_doesNotBlockForever(t *testing.T) {
	// Arrange
	a := make(chan int, 1)
	b := make(chan int)
	a <- 42

	// Act + Assert
	done := make(chan struct{})
	go func() {
		_ = Race(a, b)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Race blocked forever")
	}
}
