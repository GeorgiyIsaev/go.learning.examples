// ЗАДАЧА 2
// Напишите функцию EvenOrOdd(n int) string, которая
// возвращает "even", если число чётное, и "odd", если нечётное.
// В main вызовите её для чисел от 1 до 5 и выведите результат.

package main

import "fmt"

func main() {
	for i := 1; i <= 5; i++ {
		val := EvenOrOdd(i)
		fmt.Println("Резульатат", i, val)
		
	}
}

func EvenOrOdd(n int) string {
	if n%2 == 0 {
		return "even"
	}
	return "odd"
}
