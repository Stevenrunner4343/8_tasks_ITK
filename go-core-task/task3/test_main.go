package main

import (
	"reflect"
	"testing"
)

func TestStringIntMap_Add(t *testing.T) {
	tests := []struct {
		name string
		key  string
		val  int
		want int
	}{
		{"add one", "hello", 5, 1},
		{"add another", "world", 10, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &StringIntMap{}
			m.Add(tt.key, tt.val)
			if len(m.StringIntMap) != tt.want {
				t.Errorf("len = %v, want %v", len(m.StringIntMap), tt.want)
			}
			if m.StringIntMap[0].key != tt.key || m.StringIntMap[0].value != tt.val {
				t.Errorf("got %v, want %v", m.StringIntMap[0], Pair{tt.key, tt.val})
			}
		})
	}
}

func TestStringIntMap_Remove(t *testing.T) {
	tests := []struct {
		name  string
		setup func() *StringIntMap
		key   string
		want  []Pair
	}{
		{
			"remove existing",
			func() *StringIntMap {
				m := &StringIntMap{}
				m.Add("a", 1)
				m.Add("b", 2)
				return m
			},
			"a",
			[]Pair{{"b", 2}},
		},
		{
			"remove non-existing",
			func() *StringIntMap {
				m := &StringIntMap{}
				m.Add("a", 1)
				return m
			},
			"b",
			[]Pair{{"a", 1}},
		},
		{
			"remove middle",
			func() *StringIntMap {
				m := &StringIntMap{}
				m.Add("a", 1)
				m.Add("b", 2)
				m.Add("c", 3)
				return m
			},
			"b",
			[]Pair{{"a", 1}, {"c", 3}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := tt.setup()
			m.Remove(tt.key)
			if !reflect.DeepEqual(m.StringIntMap, tt.want) {
				t.Errorf("got %v, want %v", m.StringIntMap, tt.want)
			}
		})
	}
}

func TestStringIntMap_Exists(t *testing.T) {
	m := &StringIntMap{}
	m.Add("a", 1)
	m.Add("b", 2)

	tests := []struct {
		key  string
		want bool
	}{
		{"a", true},
		{"b", true},
		{"c", false},
	}

	for _, tt := range tests {
		if got := m.Exists(tt.key); got != tt.want {
			t.Errorf("Exists(%v) = %v, want %v", tt.key, got, tt.want)
		}
	}
}

func TestStringIntMap_Get(t *testing.T) {
	m := &StringIntMap{}
	m.Add("a", 1)
	m.Add("b", 2)

	tests := []struct {
		key     string
		wantVal int
		wantOk  bool
	}{
		{"a", 1, true},
		{"b", 2, true},
		{"c", 0, false},
	}

	for _, tt := range tests {
		gotVal, gotOk := m.Get(tt.key)
		if gotVal != tt.wantVal || gotOk != tt.wantOk {
			t.Errorf("Get(%v) = (%v, %v), want (%v, %v)", tt.key, gotVal, gotOk, tt.wantVal, tt.wantOk)
		}
	}
}

func TestStringIntMap_Copy(t *testing.T) {
	m := &StringIntMap{}
	m.Add("a", 1)
	m.Add("b", 2)

	got := m.Copy(m.StringIntMap)
	want := []Pair{{"a", 1}, {"b", 2}}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("Copy() = %v, want %v", got, want)
	}

	// Проверка что копия независима
	got[0] = Pair{"x", 999}
	if reflect.DeepEqual(got, m.StringIntMap) {
		t.Error("Copy should be independent")
	}
}

func TestStringIntMap_Integration(t *testing.T) {
	m := &StringIntMap{}

	// Add
	m.Add("a", 1)
	m.Add("b", 2)
	m.Add("c", 3)

	// Exists
	if !m.Exists("b") {
		t.Error("b should exist")
	}

	// Get
	val, ok := m.Get("b")
	if !ok || val != 2 {
		t.Errorf("Get b = %v, %v, want 2, true", val, ok)
	}

	// Remove
	m.Remove("b")
	if m.Exists("b") {
		t.Error("b should be removed")
	}

	// Copy
	copy := m.Copy(m.StringIntMap)
	if len(copy) != 2 {
		t.Errorf("copy len = %v, want 2", len(copy))
	}
}
