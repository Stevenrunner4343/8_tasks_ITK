package main

import (
	"sync"
	"testing"
)

// Исправленный конструктор - функция, а не метод
func NewWaitGroup() *WaitGroup {
	return &WaitGroup{
		semaphore: make(chan struct{}),
	}
}

func TestWaitGroup(t *testing.T) {
	wg := NewWaitGroup()
	var mu sync.Mutex
	counter := 0

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			mu.Lock()
			counter++
			mu.Unlock()
			wg.Done()
		}()
	}

	wg.Wait()

	if counter != 10 {
		t.Errorf("Expected 10, got %v", counter)
	}
}

func TestWaitGroupZero(t *testing.T) {
	wg := NewWaitGroup()
	wg.Wait() // Не блокируется
}

func TestWaitGroupMultiple(t *testing.T) {
	wg := NewWaitGroup()
	counter := 0

	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func() {
			counter++
			wg.Done()
		}()
	}

	wg.Wait()

	if counter != 2 {
		t.Errorf("Expected 2, got %v", counter)
	}
}

func TestWaitGroupPanic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic")
		}
	}()

	wg := NewWaitGroup()
	wg.Add(1)
	wg.Done()
	wg.Done() // Паника
}
