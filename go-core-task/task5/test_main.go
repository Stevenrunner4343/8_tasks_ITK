package main

import (
	"reflect"
	"sort"
	"testing"
)

func TestSortSlice(t *testing.T) {
	tests := []struct {
		s1   []int
		s2   []int
		want []int
		ok   bool
	}{
		{[]int{65, 3, 58, 678, 64}, []int{64, 2, 3, 43}, []int{64, 3}, true},
		{[]int{1, 2, 3}, []int{4, 5, 6}, []int{}, false},
		{[]int{}, []int{1, 2}, []int{}, false},
		{[]int{1, 2}, []int{}, []int{}, false},
		{[]int{1, 2, 3}, []int{1, 2, 3}, []int{1, 2, 3}, true},
		{[]int{1, 1, 2}, []int{1, 2, 3}, []int{1, 2}, true},
		{[]int{-1, 0, 1}, []int{0, 2, 3}, []int{0}, true},
	}

	for _, tt := range tests {
		got, ok := sortSlice(tt.s1, tt.s2)
		sort.Ints(got)
		sort.Ints(tt.want)

		if !reflect.DeepEqual(got, tt.want) || ok != tt.ok {
			t.Errorf("sortSlice(%v, %v) = %v, %v, want %v, %v", tt.s1, tt.s2, got, ok, tt.want, tt.ok)
		}
	}
}

// Тест с глобальными переменными
func TestSortSliceGlobal(t *testing.T) {
	oldA, oldB := a, b
	defer func() { a, b = oldA, oldB }()

	a = []int{65, 3, 58, 678, 64}
	b = []int{64, 2, 3, 43}

	got, ok := sortSlice(a, b)
	want := []int{64, 3}
	sort.Ints(got)
	sort.Ints(want)

	if !reflect.DeepEqual(got, want) || !ok {
		t.Errorf("got %v, %v, want %v, true", got, ok, want)
	}
}
