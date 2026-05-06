package exercise

import (
	"reflect"
	"sync"
	"testing"
)

func TestTee_bothReceiveAll(t *testing.T) {
	// Arrange
	in := make(chan int)
	go func() {
		defer close(in)
		for i := 1; i <= 5; i++ {
			in <- i
		}
	}()

	// Act
	out1, out2 := Tee(in)
	var got1, got2 []int
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for v := range out1 {
			got1 = append(got1, v)
		}
	}()
	go func() {
		defer wg.Done()
		for v := range out2 {
			got2 = append(got2, v)
		}
	}()
	wg.Wait()

	// Assert
	want := []int{1, 2, 3, 4, 5}
	if !reflect.DeepEqual(got1, want) {
		t.Errorf("out1 got %v, want %v", got1, want)
	}
	if !reflect.DeepEqual(got2, want) {
		t.Errorf("out2 got %v, want %v", got2, want)
	}
}

func TestTee_closesBothOnInputClose(t *testing.T) {
	// Arrange
	in := make(chan int)
	close(in)

	// Act
	out1, out2 := Tee(in)
	_, ok1 := <-out1
	_, ok2 := <-out2

	// Assert
	if ok1 || ok2 {
		t.Errorf("expected both outputs closed (ok1=%v ok2=%v)", ok1, ok2)
	}
}
