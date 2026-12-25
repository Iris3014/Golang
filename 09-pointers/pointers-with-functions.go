package main

import "fmt"

// Function accepting a pointer
func updateValue(ptr *int) {
	*ptr = 100
}

func main() {

	number := 25

	fmt.Println("Before Function:", number)

	// Passing address of variable
	updateValue(&number)

	fmt.Println("After Function:", number)
}
