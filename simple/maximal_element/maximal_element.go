// Напишите функцию Max(nums []int) (int, error), которая 
// возвращает максимальное значение в срезе. 
// Если срез пуст, нужно вернуть ошибку errors.
// New("slice is empty"). 
// В main протестируйте как на пустом, так и на непустом срезе.

package main

import (
    "errors"
    "fmt"
)

func Max(nums []int) (int, error) {
    if len(nums) == 0 {
        return 0, errors.New("slice is empty")
    }
    max := nums[0]
    for _, v := range nums[1:] {
        if v > max {
            max = v
        }
    }
    return max, nil
}

func main() {
    data := []int{5, 2, 8, 1, 9}
    if m, err := Max(data); err != nil {
        fmt.Println("Error:", err)
    } else {
        fmt.Println("Max:", m)
    }

    empty := []int{}
    if _, err := Max(empty); err != nil {
        fmt.Println("Error:", err)
    }
}
