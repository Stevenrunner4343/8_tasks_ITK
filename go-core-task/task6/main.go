package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {

	ch := make(chan int)
	go func() {
		for i := 0; i < 10; i++ {
			randomNum := rand.Intn(10)
			ch <- randomNum
			fmt.Println("Записали в канал число", randomNum)
			time.Sleep(500 * time.Millisecond)

		}
		close(ch)

	}()

	for range ch {
		go func() {
			num := <-ch
			fmt.Println("случайнвй счётчик в работе", num)

		}()

	}

}

/*

#### Задание 6

Напишите генератор случайных чисел используя небуфферизированный канал.

* Напишите unit тесты к созданным функциям

---
*/
