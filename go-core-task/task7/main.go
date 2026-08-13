package main

import (
	"fmt"
	"sync"
)

var wg = sync.WaitGroup{}

func MergeChannels(channels ...chan int) chan int {
	outChan := make(chan int, 100)

	for _, v := range channels {
		wg.Add(1)
		go func(ch chan int) {
			for _, item := range channels {
				value := <-item
				outChan <- value
			}

			defer wg.Done()
		}(v)

	}
	wg.Wait()
	close(outChan)
	return outChan

}

func main() {

	finalchan := MergeChannels()
	for v := range finalchan {
		fmt.Println("все что получили из канала", v)

	}

	// close(finalchan)

}

/*
#### Задание 7

Напишите программу на Go, которая сливает N каналов в один.

* Напишите unit тесты к созданным функциям

либо через дженерики лио слайс каналов




	ch1 := make(chan int, 3)
	ch2 := make(chan int, 3)
	ch3 := make(chan int, 3)

	ch1 <- 1
	ch1 <- 2
	ch1 <- 3

	close(ch1)

	ch2 <- 4
	ch2 <- 5
	ch2 <- 6
	close(ch2)

	ch3 <- 7
	ch3 <- 8
	ch3 <- 9
	close(ch3)


*/
