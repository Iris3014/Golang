package main

import "fmt"

func main() {
	for i := 1; i <= 3; i++ {
		fmt.Println("Outer Loop:", i)

		for j := 1; j <= 3; j++ {
			fmt.Println("Inner Loop:", j)
		}
	}

	// Multiplication table
	fmt.Println("\nMultiplication Table:")

	for i := 1; i <= 5; i++ {
		for j := 1; j <= 5; j++ {
			fmt.Printf("%d ", i*j)
		}

		fmt.Println()
	}
}
