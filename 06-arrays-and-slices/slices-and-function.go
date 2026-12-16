package main

import "fmt"

func calculateTotal(numbers []int) int {
	total := 0

	for _, number := range numbers {
		total += number
	}

	return total
}

func doubleValues(numbers []int) {
	for i := range numbers {
		numbers[i] *= 2
	}
}

func main() {
	numbers := []int{10, 20, 30, 40}

	fmt.Println("Total:", calculateTotal(numbers))

	doubleValues(numbers)

	fmt.Println("Doubled values:", numbers)
}
