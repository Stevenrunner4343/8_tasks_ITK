package main

import "fmt"

var a = []int{65, 3, 58, 678, 64}
var b = []int{64, 2, 3, 43}

func sortSlice(slice1 []int, slice2 []int) ([]int, bool) {
	Mymap := make(map[int]int)
	var output []int
	state := false
	for i, v := range slice1 {
		Mymap[v] = i
	}

	for _, v := range slice2 {
		if _, ok := Mymap[v]; ok {
			output = append(output, v)
			state = true
		}
	}
	return output, state
}
func main() {
	slice, ok := sortSlice(a, b)

	fmt.Println(slice, ok)

}

/*
#### Задание 5

На вход подаются два неупорядоченных слайса int любой длины.
Например:
```
a := []int{65, 3, 58, 678, 64}
b := []int{64, 2, 3, 43}
```
Напишите функцию, которая проверяет, есть ли пересечения значений между двумя слайсами и возвращает:
- bool значение есть ли хотя бы одно пересечение в значениях входных срезов
- срез []int с пересеченными значениями (если таких значений нет, то возвращать пустой срез).
Т. е. если взать слайсы a и b из премере, то вернет ```true, []int{64, 3}```.

* Напишите unit тесты к созданным функциям

---
*/
