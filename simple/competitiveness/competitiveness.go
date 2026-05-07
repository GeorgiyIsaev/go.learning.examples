// Задача - Горутина и канал (конкурентность)
// Условие:
// Напишите программу, которая запускает горутину, вычисляющую 
// квадраты чисел от 1 до 5 и отправляющую результаты в канал. 
// Главная горутина должна получить и вывести все результаты.
// Используйте буферизированный канал размера 5.
// Концепты: горутины, каналы, sync.WaitGroup (необязательно, можно просто for range).

package main

import "fmt"

func squares(nums []int, ch chan int) {
    for _, n := range nums {
        ch <- n * n
    }
    close(ch)
}

func main() {
    numbers := []int{1, 2, 3, 4, 5}
    ch := make(chan int, len(numbers)) // буферизированный
    go squares(numbers, ch)

    for v := range ch {
        fmt.Println(v)
    }
}