// ЗАДАЧА 3 
// Напишите функцию Sum(nums []int) int, которая 
// принимает срез целых чисел и возвращает их сумму. 
// В main создайте срез []int{10, 20, 30, 40} и выведите результат.

package main

import "fmt"

func main() {
	srez := []int{10, 20, 30, 40}
    fmt.Println("Sum:", Sum(srez)) 

}

func Sum(nums []int) int {
    total := 0
    for _, v := range nums {
        total += v
    }
    return total
}