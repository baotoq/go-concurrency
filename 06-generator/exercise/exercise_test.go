package exercise

import (
	"reflect"
	"testing"
)

func TestFrom_yieldsAllItems(t *testing.T) {
	// Arrange
	want := []int{1, 2, 3, 4, 5}

	// Act
	var got []int
	for v := range From(want...) {
		got = append(got, v)
	}

	// Assert
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFrom_preservesOrder(t *testing.T) {
	// Arrange
	want := []string{"a", "b", "c"}

	// Act
	var got []string
	for v := range From(want...) {
		got = append(got, v)
	}

	// Assert
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFrom_emptyInput(t *testing.T) {
	// Arrange + Act
	out := From[int]()
	_, ok := <-out

	// Assert
	if ok {
		t.Error("expected closed channel for empty input")
	}
}
