// Задача - Работа с файлом: запись и чтение (os, io)
// Напишите программу, которая:
// Создаёт файл data.txt и записывает в него строку "Hello, Go!".
// Затем читает содержимое файла и выводит его в консоль.
// После чтения файл должен быть удалён.
// Используйте os.Create, io.WriteString, os.Open, io.ReadAll, os.Remove. 
// Не забудьте про обработку ошибок и закрытие файлов.

package main

import (
    "fmt"
    "io"
    "os"
)

func main() {
    // Запись
    file, err := os.Create("data.txt")
    if err != nil {
        panic(err)
    }
    _, err = io.WriteString(file, "Hello, Go!")
    file.Close() // закрываем перед чтением
    if err != nil {
        panic(err)
    }

    // Чтение
    file, err = os.Open("data.txt")
    if err != nil {
        panic(err)
    }
    data, err := io.ReadAll(file)
    file.Close()
    if err != nil {
        panic(err)
    }
    fmt.Println("Содержимое:", string(data))

    // Удаление
    err = os.Remove("data.txt")
    if err != nil {
        panic(err)
    }
    fmt.Println("Файл удалён")
}