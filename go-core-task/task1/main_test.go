package main

import (
	"reflect"
	"testing"
)

// Тест для getType
func TestGetType(t *testing.T) {
	// Проверяем int
	result := GetType(42)
	if result[42] != reflect.TypeOf(42) {
		t.Errorf("Ожидался тип int, получил %v", result[42])
	}

	// Проверяем string
	result = GetType("Golang")
	if result["Golang"] != reflect.TypeOf("Golang") {
		t.Errorf("Ожидался тип string, получил %v", result["Golang"])
	}

	// Проверяем bool
	result = GetType(true)
	if result[true] != reflect.TypeOf(true) {
		t.Errorf("Ожидался тип bool, получил %v", result[true])
	}

	// Проверяем float64
	result = GetType(3.14)
	if result[3.14] != reflect.TypeOf(3.14) {
		t.Errorf("Ожидался тип float64, получил %v", result[3.14])
	}
}

// Тест для foo (проверяем, что возвращает строку с солью)
func TestFoo(t *testing.T) {
	// Сохраняем оригинальные данные
	oldSlice := MixedSlice
	defer func() { MixedSlice = oldSlice }()

	// Подставляем тестовые данные
	MixedSlice = []any{42, 3.14, "test"}

	result := Foo()

	// Проверяем, что результат не пустой
	if result == "" {
		t.Error("Результат пустой")
	}

	// Проверяем, что содержит соль
	if !contains(result, "ivan_golang_2026") {
		t.Errorf("Результат не содержит соль: %v", result)
	}

	// Проверяем длину (64 символа хеша + 16 символов соли = 80)
	if len(result) != 80 {
		t.Errorf("Ожидалась длина 80, получили %d", len(result))
	}
}

// Вспомогательная функция для проверки подстроки
func contains(str, substr string) bool {
	for i := 0; i <= len(str)-len(substr); i++ {
		if str[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
