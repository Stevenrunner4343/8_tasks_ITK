package main

import "fmt"

var numbers = []uint8{2, 3, 4, 5, 6, 7, 8, 9, 10, 15}

func main() {
	ch1 := make(chan uint8)
	ch2 := make(chan float32)

	go func() {
		for _, v := range numbers {
			ch1 <- v
		}
		close(ch1)
	}()

	go func() {
		for i := range ch1 {

			floatNum := float32(i)
			cubeNum := floatNum * floatNum * floatNum
			ch2 <- cubeNum
		}
		close(ch2)
	}()

	for i := range ch2 {
		fmt.Println("то что получилось в конечном итоге", i)

	}

}

/*#### Задание 9

Сделать конвейер чисел
Даны два канала.
В первый пишутся числа типа uint8. Нужно, чтобы числа читались из первого канала по мере поступления,
затем эти числа должны преобразовываться в float64 и возводиться в куб и результат записывался во второй канал.

Напишите main функцию, в которой протестируете весь вышеописанный функционал. Выведите результаты на экран.

* Напишите unit тесты к созданным функциям*/
