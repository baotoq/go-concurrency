package exercise

import (
	"reflect"
	"testing"
)

func TestEcho_uppercases(t *testing.T) {
	// Arrange
	in := make(chan string)
	go func() {
		defer close(in)
		in <- "hello"
		in <- "world"
	}()

	// Act
	out := Echo(in)
	var got []string
	for s := range out {
		got = append(got, s)
	}

	// Assert
	want := []string{"HELLO", "WORLD"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestEcho_closesWhenInputCloses(t *testing.T) {
	// Arrange
	in := make(chan string)
	close(in)

	// Act
	out := Echo(in)
	_, ok := <-out

	// Assert
	if ok {
		t.Error("output channel should be closed when input is closed")
	}
}
