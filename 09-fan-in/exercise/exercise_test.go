package exercise

import (
	"reflect"
	"sort"
	"testing"
)

func TestMerge_combinesAllInputs(t *testing.T) {
	// Arrange
	a := gen(1, 2, 3)
	b := gen(4, 5, 6)
	c := gen(7, 8, 9)

	// Act
	var got []int
	for v := range Merge(a, b, c) {
		got = append(got, v)
	}
	sort.Ints(got)

	// Assert
	want := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMerge_singleInput(t *testing.T) {
	// Arrange
	in := gen(1, 2, 3)

	// Act
	var got []int
	for v := range Merge(in) {
		got = append(got, v)
	}

	// Assert
	want := []int{1, 2, 3}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMerge_noInputs(t *testing.T) {
	// Arrange + Act
	out := Merge[int]()
	_, ok := <-out

	// Assert
	if ok {
		t.Error("output should be closed when there are no inputs")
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
