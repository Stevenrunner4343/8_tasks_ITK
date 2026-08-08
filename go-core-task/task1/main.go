package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"reflect"
	"strings"
)

func GetType(input any) map[any]any {

	randomMap := make(map[any]any)

	randomMap[input] = reflect.TypeOf(input)
	fmt.Println(randomMap)
	return randomMap

}

var numDecimal int = 42
var numOctal int = 052
var numHexadecimal int = 0x2A
var pi float64 = 3.14
var name string = "Golang"
var isActive bool = true
var complexNum complex64 = 1 + 2i

var MixedSlice = []any{
	numDecimal,
	numOctal,
	numHexadecimal,
	pi,
	name,
	isActive,
	complexNum,
}

func Foo() string {
	for _, v := range MixedSlice {
		GetType(v)
	}
	var builder strings.Builder

	for _, v := range MixedSlice {

		builder.WriteString(fmt.Sprint(v))
	}
	// runes := []rune(builder.String()
	btc := sha256.Sum256([]byte(builder.String()))

	btcHash := hex.EncodeToString(btc[:])
	saltBTc := btcHash[:32] + "ivan_golang_2026" + btcHash[32:]

	fmt.Println(saltBTc)
	return saltBTc
}

func main() {
	Foo()
}

/*
### Задание 1
Напишите программу на Go, которая:

1. Создает несколько переменных различных типов данных прсотйо пишем в слайс

int (три числа в десятичной, восьмеричной и шеснадцатиричной системах)
float64
string
bool
complex64
```
2. Определяет тип каждой переменной и выводит его на экран.// с помощью type of
3. Преобразует все переменные в строковый тип и объединяет их в одну строку.// че там  fmt.sprint и потом strings.builder
4. Преобразовать эту строку в срез рун. // просто пишет в слайс рун то что билдео дал
5. Захэшировать этот срез рун SHA256, добавив в середину соль "go-2024" и вывести результат.// это гуглим

* Напишите unit тесты к созданным функциям

Напишите main функцию, в которой протестируете весь вышеописанный функционал. Выведите результаты на экран.

Входные числа из пункта 1 могут быть:
```
var numDecimal int = 42           // Десятичная система
var numOctal int = 052            // Восьмеричная система
var numHexadecimal int = 0x2A     // Шестнадцатиричная система
var pi float64 = 3.14             // Тип float64
var name string = "Golang"         // Тип string
var isActive bool = true           // Тип bool
var complexNum complex64 = 1 + 2i  // Тип complex64
```

---*/
