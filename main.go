package main

import (
	"fmt"
	"os"
	"strconv"
	"go-calculator/calculator"
)

func main() {

	if len(os.Args) != 4 {
		fmt.Println("Usage: go run main.go [add|sub|mul|div] num1 num2")
		return
	}

	op := os.Args[1]

	num1, err1 := strconv.ParseFloat(os.Args[2], 64)
	num2, err2 := strconv.ParseFloat(os.Args[3], 64)

	if err1 != nil || err2 != nil {
		fmt.Println("Error: Please enter valid numbers")
		return
	}

	result, err := calculator.Calculate(op, num1, num2)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("Result: %.2f\n", result)
}
