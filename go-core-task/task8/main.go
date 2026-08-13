package main

import (
	"fmt"
	"sync"
)

type WaitGroup struct {
	counter   int
	mu        sync.Mutex
	semaphore chan struct{}
}

func (wg *WaitGroup) Add(n int) {
	wg.mu.Lock()
	wg.counter += n
	wg.mu.Unlock()
}

func (wg *WaitGroup) Done() {
	wg.mu.Lock()
	wg.counter--
	if wg.counter == 0 {
		close(wg.semaphore)
	}
	wg.mu.Unlock()
}

func (wg *WaitGroup) Wait() {
	<-wg.semaphore
}

func (*WaitGroup) NewWaitGroup() *WaitGroup {
	return &WaitGroup{
		semaphore: make(chan struct{}),
	}
}
func main() {
	var wg WaitGroup
	wg.NewWaitGroup()
	for range 10 {

		wg.Add(1)

		go func() {
			fmt.Println("вызов горутины ")

			defer wg.Done()

		}()
	}
	wg.Wait()

}

/*#### Задание 8

Сделать кастомную waitGroup на семафоре, не используя sync.WaitGroup.



* Напишите unit тесты к созданным функциям

---*/
