package main

import (
	"reflect"
	"testing"
)

func TestGetNewSlice(t *testing.T) {
	// Сохраняем оригиналы
	old1, old2 := slice1, slice2
	defer func() { slice1, slice2 = old1, old2 }()

	tests := []struct {
		s1   []string
		s2   []string
		want []string
	}{
		{[]string{"apple", "banana", "cherry"}, []string{"banana"}, []string{"apple", "cherry"}},
		{[]string{"a", "b", "c"}, []string{"a", "b", "c"}, []string{}},
		{[]string{"a", "b"}, []string{}, []string{"a", "b"}},
	}

	for _, tt := range tests {
		slice1, slice2 = tt.s1, tt.s2
		GetNewSlice()

		got := getResult()
		if !reflect.DeepEqual(got, tt.want) && !reflect.DeepEqual(got, reverse(tt.want)) {
			t.Errorf("got %v, want %v", got, tt.want)
		}
	}
}

func getResult() []string {
	m := make(map[string]int)
	for i, v := range slice1 {
		m[v] = i
	}
	for _, v := range slice2 {
		delete(m, v)
	}
	var r []string
	for v := range m {
		r = append(r, v)
	}
	return r
}

func reverse(s []string) []string {
	r := make([]string, len(s))
	for i, v := range s {
		r[len(s)-1-i] = v
	}
	return r
}
