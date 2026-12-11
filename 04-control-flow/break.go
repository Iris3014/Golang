package main

import "fmt"

func main() {
	fmt.Println("Break Example:")

	for i := 1; i <= 10; i++ {
		if i == 5 {
			break
		}

		fmt.Println(i)
	}

	fmt.Println("\nContinue Example:")

	for i := 1; i <= 10; i++ {
		if i == 5 {
			continue
		}

		fmt.Println(i)
	}
}
