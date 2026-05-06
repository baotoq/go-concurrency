package exercise

import (
	"fmt"
	"sync"
	"testing"
)

func TestCache_getMissing(t *testing.T) {
	// Arrange
	c := New[string, int]()

	// Act
	got, ok := c.Get("nope")

	// Assert
	if ok {
		t.Errorf("ok=true on missing key, got value=%d", got)
	}
}

func TestCache_setThenGet(t *testing.T) {
	// Arrange
	c := New[string, int]()

	// Act
	c.Set("a", 1)
	c.Set("b", 2)
	got, ok := c.Get("a")

	// Assert
	if !ok || got != 1 {
		t.Errorf("Get(a) got (%d, %v), want (1, true)", got, ok)
	}
}

func TestCache_overwrite(t *testing.T) {
	// Arrange
	c := New[string, int]()
	c.Set("k", 1)

	// Act
	c.Set("k", 2)
	got, ok := c.Get("k")

	// Assert
	if !ok || got != 2 {
		t.Errorf("Get(k) got (%d, %v), want (2, true)", got, ok)
	}
}

func TestCache_concurrentReadWrite(t *testing.T) {
	// Arrange
	c := New[string, int]()
	for i := range 100 {
		c.Set(fmt.Sprintf("k%d", i), i)
	}

	// Act: many readers, some writers
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 100 {
				_, _ = c.Get(fmt.Sprintf("k%d", j))
			}
			_ = i
		}()
	}
	for i := range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Set(fmt.Sprintf("k%d", i), i*100)
		}()
	}
	wg.Wait()

	// Assert: any pre-set key should still be readable
	if _, ok := c.Get("k50"); !ok {
		t.Error("expected k50 to still be present")
	}
}
