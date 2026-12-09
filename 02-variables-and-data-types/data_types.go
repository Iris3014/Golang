package main

import "fmt"

func main() {
	var age int = 24
	var price float64 = 99.99
	var name string = "Shruti"
	var isActive bool = true
	var grade rune = 'A'
	var symbol byte = 'J'

	fmt.Printf("Age: %v | Type: %T\n", age, age)
	fmt.Printf("Price: %v | Type: %T\n", price, price)
	fmt.Printf("Name: %v | Type: %T\n", name, name)
	fmt.Printf("Active: %v | Type: %T\n", isActive, isActive)
	fmt.Printf("Grade: %v | Type: %T\n", grade, grade)
	fmt.Printf("Symbol: %v | Type: %T\n", symbol, symbol)
}
