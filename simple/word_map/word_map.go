// Задача 4
// Напишите функцию WordCount(s string) map[string]int, которая
// принимает строку, разбивает её на слова (разделитель — пробелы) и
// возвращает map — количество вхождений каждого слова.
// Пример: "cat dog cat" → map["cat":2, "dog":1].

package main

import (
	"fmt"
	"strings"
)

func main() {
	text := "cat dog cat"
	dictionary := WordCount(text)
	fmt.Println(dictionary)
}

func WordCount(s string) map[string]int {
	words := strings.Split(s, " ")
	dictionary := make(map[string]int)
	for _, word := range words {
		dictionary[word]++
	}
	return dictionary
}
