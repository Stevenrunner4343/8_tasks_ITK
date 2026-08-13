package main

import (
	"reflect"
	"testing"
)

func TestPipeline(t *testing.T) {
	nums := []uint8{2, 3, 4, 5}

	ch1 := make(chan uint8)
	ch2 := make(chan float32)

	go func() {
		for _, v := range nums {
			ch1 <- v
		}
		close(ch1)
	}()

	go func() {
		for v := range ch1 {
			ch2 <- float32(v) * float32(v) * float32(v)
		}
		close(ch2)
	}()

	var got []float32
	for v := range ch2 {
		got = append(got, v)
	}

	want := []float32{8, 27, 64, 125}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestPipelineEmpty(t *testing.T) {
	ch1 := make(chan uint8)
	ch2 := make(chan float32)

	go func() {
		close(ch1)
	}()

	go func() {
		for v := range ch1 {
			ch2 <- float32(v) * float32(v) * float32(v)
		}
		close(ch2)
	}()

	count := 0
	for range ch2 {
		count++
	}

	if count != 0 {
		t.Errorf("got %v, want 0", count)
	}
}
