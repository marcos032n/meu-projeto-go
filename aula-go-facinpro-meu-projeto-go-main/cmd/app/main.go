// Arquivo principal do programa (entrypoint)
// Convenção de mercado: colocar em cmd/<nome-app>/main.go
package main

// Importa os pacotes necessários 
import (
    "fmt"
    "github.com/marcos032n/meu-projeto-go/internal/hello"
    "github.com/marcos032n/meu-projeto-go/internal/fibonacci"
)

// Função principal do programa
func main() {
    fmt.Println("🚀 Meu primeiro projeto em Go com estrutura de mercado!")
    hello.SayHello()

     n := 10
    fmt.Printf("O %dº número de Fibonacci é: %d\n", n, fibonacci.Fibonacci(n))
}

