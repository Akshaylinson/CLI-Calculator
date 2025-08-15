package main

import (
    "fmt"
)

func main() {
    var num1, num2 float64
    var operator string

    fmt.Println("=== Simple CLI Calculator ===")
    fmt.Print("Enter first number: ")
    fmt.Scanln(&num1)

    fmt.Print("Enter operator (+, -, *, /): ")
    fmt.Scanln(&operator)

    fmt.Print("Enter second number: ")
    fmt.Scanln(&num2)

    var result float64
    var valid bool = true

    switch operator {
    case "+":
        result = add(num1, num2)
    case "-":
        result = subtract(num1, num2)
    case "*":
        result = multiply(num1, num2)
    case "/":
        if num2 != 0 {
            result = divide(num1, num2)
        } else {
            fmt.Println("Error: Division by zero!")
            valid = false
        }
    default:
        fmt.Println("Invalid operator!")
        valid = false
    }

    if valid {
        fmt.Printf("Result: %.2f\n", result)
    }
}

// Functions for operations
func add(a, b float64) float64 {
    return a + b
}

func subtract(a, b float64) float64 {
    return a - b
}

func multiply(a, b float64) float64 {
    return a * b
}

func divide(a, b float64) float64 {
    return a / b
}
