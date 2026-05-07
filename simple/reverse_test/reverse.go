// Задача 10. Юнит-тест для функции (пакет testing)
// Условие:
// У вас есть функция Reverse(s string) string,
// которая переворачивает строку.
// Напишите файл с тестами, который проверяет:
// Reverse("hello") == "olleh"
// Reverse("") == ""
// Reverse("a") == "a"
// Также добавьте бенчмарк для этой функции.
// Концепты: создание *_test.go, табличные тесты, бенчмарки.

package main

import "fmt"

func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func main() {
	text := "Мой текст"
	fmt.Println(text)
	fmt.Println(Reverse(text))
}
