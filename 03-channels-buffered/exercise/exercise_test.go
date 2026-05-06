package exercise

import (
	"reflect"
	"testing"
)

func TestBatch_evenBatches(t *testing.T) {
	// Arrange
	in := make(chan int)
	go func() {
		defer close(in)
		for i := 1; i <= 6; i++ {
			in <- i
		}
	}()

	// Act
	var got [][]int
	for b := range Batch(in, 3) {
		got = append(got, b)
	}

	// Assert
	want := [][]int{{1, 2, 3}, {4, 5, 6}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestBatch_partialFinalBatch(t *testing.T) {
	// Arrange
	in := make(chan int)
	go func() {
		defer close(in)
		for i := 1; i <= 7; i++ {
			in <- i
		}
	}()

	// Act
	var got [][]int
	for b := range Batch(in, 3) {
		got = append(got, b)
	}

	// Assert
	want := [][]int{{1, 2, 3}, {4, 5, 6}, {7}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestBatch_emptyInput(t *testing.T) {
	// Arrange
	in := make(chan int)
	close(in)

	// Act
	var got [][]int
	for b := range Batch(in, 3) {
		got = append(got, b)
	}

	// Assert
	if len(got) != 0 {
		t.Errorf("expected no batches, got %v", got)
	}
}
