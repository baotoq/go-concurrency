package exercise

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestGroup_allSucceed(t *testing.T) {
	// Arrange
	g, _ := WithContext(context.Background())
	var done atomic.Int64

	// Act
	for range 5 {
		g.Go(func() error {
			done.Add(1)
			return nil
		})
	}
	err := g.Wait()

	// Assert
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if got := done.Load(); got != 5 {
		t.Errorf("ran %d goroutines, want 5", got)
	}
}

func TestGroup_firstErrorReturned(t *testing.T) {
	// Arrange
	g, _ := WithContext(context.Background())
	want := errors.New("boom")

	// Act
	g.Go(func() error { return want })
	err := g.Wait()

	// Assert
	if !errors.Is(err, want) {
		t.Errorf("got %v, want %v", err, want)
	}
}

func TestGroup_cancelOnFirstError(t *testing.T) {
	// Arrange
	g, ctx := WithContext(context.Background())
	canceled := make(chan struct{})

	// Act: one fast failure, one long-running observer
	g.Go(func() error {
		return errors.New("fail fast")
	})
	g.Go(func() error {
		select {
		case <-ctx.Done():
			close(canceled)
			return ctx.Err()
		case <-time.After(time.Second):
			t.Error("ctx never cancelled")
			return nil
		}
	})
	_ = g.Wait()

	// Assert
	select {
	case <-canceled:
		// ok
	case <-time.After(200 * time.Millisecond):
		t.Error("sibling did not observe cancellation")
	}
}

func TestGroup_emptyWait(t *testing.T) {
	// Arrange
	g, _ := WithContext(context.Background())

	// Act + Assert
	if err := g.Wait(); err != nil {
		t.Errorf("empty group should return nil, got %v", err)
	}
}
