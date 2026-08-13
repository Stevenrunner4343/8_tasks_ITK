package main

//task2

import (
	"fmt"
	"math/rand"
)

var originalSlice []int

func Newslice() {
	for range 10 {
		originalSlice = append(originalSlice, rand.Intn(10))

	}

}

func sliceExample(input []int) []int {
	var evenNumbersOnly []int

	for _, v := range input {
		if v%2 == 0 {
			evenNumbersOnly = append(evenNumbersOnly, v)
		}

	}

	return evenNumbersOnly

}
func addElements(input []int, num int) []int {
	input = append(input, num)

	return input

}
func copySlice(input []int) []int {
	var copySlice = input
	return copySlice
}
func removeElement(input []int, idx int) []int {
	input = append(input[:idx], input[idx+1:]...)
	return input

}

func main() {
	Newslice()
	addElements(originalSlice, 5)
	sliceExample(originalSlice)

	newCopySlice := copySlice(originalSlice)
	fmt.Println("копия слайса до изменения", newCopySlice)
	originalSlice = append(originalSlice, 55)
	fmt.Println("оригинальный слайс", originalSlice)
	fmt.Println("копия слайса после изменения", newCopySlice)

	removeElement(originalSlice, 5)

}

/*
#### Задание 2

1. Создайте слайс целых чисел originalSlice, содержащий 10 произвольных значений, которые генерируются случайным
образом (при каждом запуске должны получаться новые значения)

2. Напишите функцию sliceExample, которая принимает слайс и возвращает новый слайс, содержащий только четные числа из исходного слайса.

3. Напишите функцию addElements, которая принимает слайс и число. Функция должна добавлять это число в конец слайса и возвращать новый слайс.

4. Напишите функцию copySlice, которая принимает слайс и возвращает его копию. Убедитесь, что изменения в оригинальном слайсе не влияют на его копию.

5. Напишите функцию removeElement, которая принимает слайс и индекс элемента, который нужно удалить. Функция должна возвращать новый слайс без элемента по указанному индексу.

6. Напишите main функцию, в которой протестируете все вышеописанные функции. Выведите результаты на экран.

* Напишите unit тесты к созданным функциям

Примечание.
В качестве originalSlice можно использовать ```originalSlice := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}```

*/
