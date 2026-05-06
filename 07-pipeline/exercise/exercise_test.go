package exercise

import (
	"reflect"
	"testing"
)

func TestSquare_squaresEach(t *testing.T) {
	// Arrange
	in := make(chan int)
	go func() {
		defer close(in)
		for _, v := range []int{1, 2, 3, 4, 5} {
			in <- v
		}
	}()

	// Act
	var got []int
	for v := range Square(in) {
		got = append(got, v)
	}

	// Assert
	want := []int{1, 4, 9, 16, 25}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSquare_composes(t *testing.T) {
	// Arrange
	in := make(chan int)
	go func() {
		defer close(in)
		for _, v := range []int{2, 3} {
			in <- v
		}
	}()

	// Act: x → x^2 → x^4
	var got []int
	for v := range Square(Square(in)) {
		got = append(got, v)
	}

	// Assert
	want := []int{16, 81}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSquare_emptyInput(t *testing.T) {
	// Arrange
	in := make(chan int)
	close(in)

	// Act + Assert
	for v := range Square(in) {
		t.Errorf("unexpected value %d", v)
	}
}
