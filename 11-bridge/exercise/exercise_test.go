package exercise

import (
	"reflect"
	"testing"
)

func TestBridge_flattensInOrder(t *testing.T) {
	// Arrange
	meta := make(chan (<-chan int))
	go func() {
		defer close(meta)
		meta <- gen(1, 2, 3)
		meta <- gen(4, 5)
		meta <- gen(6)
	}()

	// Act
	var got []int
	for v := range Bridge(meta) {
		got = append(got, v)
	}

	// Assert
	want := []int{1, 2, 3, 4, 5, 6}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestBridge_emptyOuter(t *testing.T) {
	// Arrange
	meta := make(chan (<-chan int))
	close(meta)

	// Act
	var got []int
	for v := range Bridge(meta) {
		got = append(got, v)
	}

	// Assert
	if len(got) != 0 {
		t.Errorf("expected no values, got %v", got)
	}
}

func TestBridge_skipsEmptyInners(t *testing.T) {
	// Arrange
	meta := make(chan (<-chan int))
	go func() {
		defer close(meta)
		meta <- gen()
		meta <- gen(42)
		meta <- gen()
	}()

	// Act
	var got []int
	for v := range Bridge(meta) {
		got = append(got, v)
	}

	// Assert
	want := []int{42}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func gen(items ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, v := range items {
			out <- v
		}
	}()
	return out
}
