// Напишите функцию Calc(a, b int, op string) (int, error), 
// которая выполняет операцию op над числами a и b. 
// Поддерживаемые операции: +, -, *, /. 
// При делении на ноль верните ошибку errors.New("division by zero"). 
// Используйте switch. 
// В main протестируйте все операции.



package main

import (
    "errors"
    "fmt"
)

func Calc(a, b int, op string) (int, error) {
    switch op {
    case "+":
        return a + b, nil
    case "-":
        return a - b, nil
    case "*":
        return a * b, nil
    case "/":
        if b == 0 {
            return 0, errors.New("division by zero")
        }
        return a / b, nil
    default:
        return 0, fmt.Errorf("unknown operation: %s", op)
    }
}

func main() {
    tests := []struct{ a, b int; op string }{
        {10, 5, "+"},
        {10, 5, "-"},
        {10, 5, "*"},
        {10, 5, "/"},
        {10, 0, "/"},
        {10, 5, "%"},
    }
    for _, t := range tests {
        res, err := Calc(t.a, t.b, t.op)
        if err != nil {
            fmt.Printf("%d %s %d -> error: %v\n", t.a, t.op, t.b, err)
        } else {
            fmt.Printf("%d %s %d = %d\n", t.a, t.op, t.b, res)
        }
    }
}