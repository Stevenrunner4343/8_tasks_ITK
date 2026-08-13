package main

import (
	"testing"
)

func TestGenerator(t *testing.T) {
	ch := make(chan int)

	go func() {
		defer close(ch)
		for i := 0; i < 5; i++ {
			ch <- i
		}
	}()

	count := 0
	for num := range ch {
		count++
		if num < 0 || num >= 10 {
			t.Errorf("num %v out of range", num)
		}
	}

	if count != 5 {
		t.Errorf("got %v, want 5", count)
	}
}

func TestChannelClose(t *testing.T) {
	ch := make(chan int)

	go func() {
		for i := 0; i < 3; i++ {
			ch <- i
		}
		close(ch)
	}()

	count := 0
	for range ch {
		count++
	}

	if count != 3 {
		t.Errorf("got %v, want 3", count)
	}
}
