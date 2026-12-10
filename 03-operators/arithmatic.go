package main

import "fmt"

func main() {
	var a, b int
	var sum int

	fmt.Print("enter first number:")
	fmt.Scanln(&a)

	fmt.Print("enter second number:")
	fmt.Scanln(&b)

	sum = a + b
	fmt.Println("sum of two numbers is:", sum)

	sum = a - b
	fmt.Println("substraction of two numbers is:", sum)

	sum = a * b
	fmt.Println("multiplication of two numbers is:", sum)

	sum = a / b
	fmt.Println("division of two numbers is:", sum)

}
