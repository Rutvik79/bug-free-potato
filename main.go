package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Welcome to the calculator app")
	fmt.Println("Type the expression you want to evaluate: <num1> <operation> <num2>")
	fmt.Println("Type the expression you want to evaluate: 5 + 3")
	fmt.Print("Type the expression you want to evaluate: ")
	reader := bufio.NewReader(os.Stdin)
	// ReadString will block until the delimiter is entered
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("An error occured while reading the input. Please try again")
		return
	}

	// remove delimiter from the string
	input = strings.TrimSuffix(input, "\r\n")
	expression := strings.Split(input, " ")
	if len(expression) < 3 {
		fmt.Println("Invalid Expression")
		os.Exit(1)
	}

	num1, err := strconv.ParseFloat(expression[0], 64)
	if err != nil {
		fmt.Println("Invalid first number")
		os.Exit(1)
	}
	operator := expression[1]
	num2, err := strconv.ParseFloat(expression[2], 64)
	if err != nil {
		fmt.Println("Invalid first number")
		os.Exit(1)
	}

	var result float64

	switch operator {
	case "+":
		result = num1 + num2
	case "-":
		result = num1 - num2
	case "*":
		result = num1 * num2
	case "/":
		if num2 == 0 {
			fmt.Println("Cannot divide by 0")
			os.Exit(1)
		}
		result = num1 / num2
	default:
		fmt.Println("Unknown operation. Use +, -, *, /")
		os.Exit(1)
	}

	fmt.Printf("%.2f %s %.2f = %.2f\n", num1, operator, num2, result)
	fmt.Println("Thanks for showing up")
}
