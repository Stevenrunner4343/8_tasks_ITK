package main

func main() {
	GetNewSlice()
}

var slice1 = []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}

var slice2 = []string{"banana", "date", "fig"}

func GetNewSlice() {
	sliceMap := make(map[string]int)
	for i, v := range slice1 {
		sliceMap[v] = i

	}

	for _, v := range slice2 {
		delete(sliceMap, v)
	}

	var finalslice []string
	for v := range sliceMap {
		finalslice = append(finalslice, v)
	}

}

/*
#### Задание 4

На вход подаются два неупорядоченных слайса строк.

Например:

slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
slice2 := []string{"banana", "date", "fig"}

Напишите функцию, которая возвращает слайс строк, содержащий элементы, которые есть в первом слайсе,
но отсутствуют во втором.

* Напишите unit тесты к созданным функциям


*/
