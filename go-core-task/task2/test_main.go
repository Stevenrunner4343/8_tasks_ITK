package main

import (
	"reflect"
	"testing"
)

func TestSliceExample(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{"even numbers", []int{1, 2, 3, 4, 5, 6}, []int{2, 4, 6}},
		{"no evens", []int{1, 3, 5, 7}, []int{}},
		{"all evens", []int{2, 4, 6, 8}, []int{2, 4, 6, 8}},
		{"empty", []int{}, []int{}},
		{"mixed", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, []int{2, 4, 6, 8, 10}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sliceExample(tt.input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("sliceExample(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestAddElements(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		num   int
		want  []int
	}{
		{"add to end", []int{1, 2, 3}, 4, []int{1, 2, 3, 4}},
		{"add to empty", []int{}, 5, []int{5}},
		{"add negative", []int{1, 2}, -3, []int{1, 2, -3}},
		{"add zero", []int{1, 2}, 0, []int{1, 2, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := addElements(tt.input, tt.num)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("addElements(%v, %v) = %v, want %v", tt.input, tt.num, got, tt.want)
			}
		})
	}
}

func TestCopySlice(t *testing.T) {
	tests := []struct {
		name  string
		input []int
	}{
		{"normal", []int{1, 2, 3, 4, 5}},
		{"empty", []int{}},
		{"single", []int{42}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := copySlice(tt.input)

			// Проверяем что копия равна оригиналу
			if !reflect.DeepEqual(got, tt.input) {
				t.Errorf("copySlice(%v) = %v, want %v", tt.input, got, tt.input)
			}

			// Проверяем что это независимая копия
			if len(got) > 0 {
				got[0] = 999
				if reflect.DeepEqual(got, tt.input) {
					t.Error("Copy should be independent from original")
				}
			}
		})
	}
}

func TestRemoveElement(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		idx   int
		want  []int
	}{
		{"remove first", []int{1, 2, 3, 4, 5}, 0, []int{2, 3, 4, 5}},
		{"remove middle", []int{1, 2, 3, 4, 5}, 2, []int{1, 2, 4, 5}},
		{"remove last", []int{1, 2, 3, 4, 5}, 4, []int{1, 2, 3, 4}},
		{"remove single", []int{42}, 0, []int{}},
		{"remove from empty", []int{}, 0, []int{}},
		{"remove with negative", []int{1, 2, 3}, -1, []int{2, 3}}, // idx = -1 удалит последний
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Сохраняем оригинал для проверки что он не изменился
			original := make([]int, len(tt.input))
			copy(original, tt.input)

			got := removeElement(tt.input, tt.idx)

			// Проверяем результат
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("removeElement(%v, %v) = %v, want %v", tt.input, tt.idx, got, tt.want)
			}

			// Проверяем что оригинал не изменился (если индекс валидный)
			if tt.idx >= 0 && tt.idx < len(tt.input) && len(tt.input) > 0 {
				if !reflect.DeepEqual(tt.input, original) {
					t.Error("Original slice should not be modified")
				}
			}
		})
	}
}

func TestNewslice(t *testing.T) {
	// Сохраняем оригинал
	oldSlice := originalSlice
	defer func() { originalSlice = oldSlice }()

	// Очищаем и создаем новый
	originalSlice = []int{}
	Newslice()

	// Проверяем длину
	if len(originalSlice) != 10 {
		t.Errorf("Newslice() len = %v, want 10", len(originalSlice))
	}

	// Проверяем что значения в диапазоне 0-9
	for i, v := range originalSlice {
		if v < 0 || v >= 10 {
			t.Errorf("originalSlice[%v] = %v, want between 0 and 9", i, v)
		}
	}
}

// Интеграционный тест
func TestIntegration(t *testing.T) {
	originalSlice = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	// Тестируем sliceExample
	evens := sliceExample(originalSlice)
	expected := []int{2, 4, 6, 8, 10}
	if !reflect.DeepEqual(evens, expected) {
		t.Errorf("sliceExample = %v, want %v", evens, expected)
	}

	// Тестируем addElements
	newSlice := addElements(originalSlice, 11)
	if len(newSlice) != 11 || newSlice[10] != 11 {
		t.Errorf("addElements failed")
	}

	// Тестируем copySlice
	copy := copySlice(originalSlice)
	copy[0] = 999
	if originalSlice[0] == 999 {
		t.Error("Copy should be independent")
	}

	// Тестируем removeElement
	removed := removeElement(originalSlice, 0)
	if len(removed) != 9 || removed[0] != 2 {
		t.Errorf("removeElement failed")
	}
}

// Бенчмарки
func BenchmarkSliceExample(b *testing.B) {
	input := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	for i := 0; i < b.N; i++ {
		sliceExample(input)
	}
}

func BenchmarkAddElements(b *testing.B) {
	input := []int{1, 2, 3, 4, 5}
	for i := 0; i < b.N; i++ {
		addElements(input, 6)
	}
}

func BenchmarkCopySlice(b *testing.B) {
	input := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	for i := 0; i < b.N; i++ {
		copySlice(input)
	}
}

func BenchmarkRemoveElement(b *testing.B) {
	input := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	for i := 0; i < b.N; i++ {
		removeElement(input, 5)
	}
}
