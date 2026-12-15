package main

import "fmt"

func calculateTotal(numbers ...int) int {
	total := 0

	for _, number := range numbers {
		total += number
	}

	return total
}

func main() {
	fmt.Println(calculateTotal(10, 20))
	fmt.Println(calculateTotal(10, 20, 30, 40))
}
