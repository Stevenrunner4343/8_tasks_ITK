package main

import "fmt"

type Pair struct {
	key   string
	value int
}
type StringIntMap struct {
	StringIntMap []Pair
}

func (m *StringIntMap) Add(key string, value int) {
	var p Pair
	p.key = key
	p.value = value

	m.StringIntMap = append(m.StringIntMap, p)
	fmt.Println("результат", m)

}

func (m *StringIntMap) Remove(key string) {
	for i, v := range m.StringIntMap {
		if v.key == key {
			m.StringIntMap = append(m.StringIntMap[:i], m.StringIntMap[i+1:]...)
			return

		}
	}
}
func (m *StringIntMap) Copy(input []Pair) []Pair {
	var CopyStringIntMap []Pair = input
	return CopyStringIntMap
}

func (m *StringIntMap) Exists(key string) bool {
	for _, v := range m.StringIntMap {

		if v.key == key {
			return true

		}
	}
	return false
}

func (m *StringIntMap) Get(key string) (int, bool) {
	for _, v := range m.StringIntMap {
		if v.key == key {
			return v.value, true
		}
	}
	return 0, false
}
func main() {
	var m StringIntMap
	m.Add("hello", 5)
	fmt.Println(m.Copy(m.StringIntMap))

}

/*
#### Задание 3

Реализуйте структуру данных StringIntMap, которая будет использоваться для хранения пар "строка - целое число". Ваша
структура должна поддерживать следующие операции:

1. Добавление элемента: Метод Add(key string, value int), который добавляет новую пару "ключ-значение" в карту.

2. Удаление элемента: Метод Remove(key string), который удаляет элемент по ключу из карты.

3. Копирование карты: Метод Copy() map[string]int, который возвращает новую карту, содержащую все элементы текущей карты.

4. Проверка наличия ключа: Метод Exists(key string) bool, который проверяет, существует ли ключ в карте.

5. Получение значения: Метод Get(key string) (int, bool), который возвращает значение по ключу и булевый флаг, указывающий на успешность операции.

* Напишите unit тесты к созданным функциям*
*/
