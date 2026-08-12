package main


import (
	"reflect"
	"sort"
	"testing"
)

func TestMergeChannels(t *testing.T) {
	// Создаем тестовые каналы
	ch1 := make(chan int, 3)
	ch2 := make(chan int, 3)
	ch3 := make(chan int, 3)

	ch1 <- 1
	ch1 <- 2
	ch1 <- 3
	close(ch1)

	ch2 <- 4
	ch2 <- 5
	ch2 <- 6
	close(ch2)

	ch3 <- 7
	ch3 <- 8
	ch3 <- 9
	close(ch3)

	// Сливаем каналы
	merged := MergeChannels(ch1, ch2, ch3)

	// Собираем результат
	var result []int
	for v := range merged {
		result = append(result, v)
	}

	// Ожидаемый результат
	expected := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	sort.Ints(result)
	sort.Ints(expected)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("got %v, want %v", result, expected)
	}
}

func TestMergeEmptyChannels(t *testing.T) {
	ch1 := make(chan int)
	ch2 := make(chan int)
	close(ch1)
	close(ch2)

	merged := MergeChannels(ch1, ch2)
	count := 0
	for range merged {
		count++
	}

	if count != 0 {
		t.Errorf("Expected 0 values, got %v", count)
	}
}

func TestMergeSingleChannel(t *testing.T) {
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3
	close(ch)

	merged := MergeChannels(ch)
	var result []int
	for v := range merged {
		result = append(result, v)
	}

	expected := []int{1, 2, 3}
	sort.Ints(result)
	sort.Ints(expected)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("got %v, want %v", result, expected)
	}
}

func TestMergeNoChannels(t *testing.T) {
	merged := MergeChannels()
	count := 0
	for range merged {
		count++
	}

	if count != 0 {
		t.Errorf("Expected 0 values, got %v", count)
	}
}