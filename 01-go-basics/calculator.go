package main

import "fmt"

func main() {

	var num1, num2 float64
	var operator string

	fmt.Print("enter first number:")
	fmt.Scanln(&num1)

	fmt.Print("enter second number:")
	fmt.Scanln(&num2)

	fmt.Print("enter operator (+, -, *, /):")
	fmt.Scanln(&operator)

	switch operator {
	case "+":
		fmt.Println("Result:", num1+num2)

	case "-":
		fmt.Println("Result:", num1-num2)

	case "*":
		fmt.Println("Result:", num1*num2)

	case "/":
		if num2 != 0 {
			fmt.Println("Result:", num1/num2)
		} else {
			fmt.Println("Error: Division by zero")
		}

	default:
		fmt.Println("Invalid operator")

	}
}
