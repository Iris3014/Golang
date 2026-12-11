package main

import "fmt"

func main() {
	// Basic for loop
	for i := 1; i <= 5; i++ {
		fmt.Println("Count:", i)
	}

	// While-style loop
	fmt.Println("\nWhile-style loop:")

	count := 1

	for count <= 5 {
		fmt.Println(count)
		count++
	}

	// Infinite loop (controlled with break)
	fmt.Println("\nLoop with break:")

	number := 1

	for {
		if number > 3 {
			break
		}

		fmt.Println(number)
		number++
	}
}
