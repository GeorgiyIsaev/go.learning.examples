package main

import "testing"

func TestReverse(t *testing.T) {
    tests := []struct {
        input, want string
    }{
        {"hello", "olleh"},
        {"", ""},
        {"a", "a"},
        {"Go!", "!oG"},
    }
    for _, tt := range tests {
        got := Reverse(tt.input)
        if got != tt.want {
            t.Errorf("Reverse(%q) = %q, want %q", tt.input, got, tt.want)
        }
    }
}

func BenchmarkReverse(b *testing.B) {
    // Определяем набор тестовых случаев (таблица)
    tests := []struct {
        name  string
        input string
    }{
        {"Short", "hello"},
        {"Long", "Lorem ipsum dolor sit amet, consectetur adipiscing elit"},
        {"Empty", ""},
        {"Unicode", "Привет, мир!"},
    }

    // Для каждого случая запускаем суб-бенчмарк
    for _, tt := range tests {
        b.Run(tt.name, func(b *testing.B) {
            for i := 0; i < b.N; i++ {
                _ = Reverse(tt.input)
            }
        })
    }
}