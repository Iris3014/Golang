package main

import "fmt"

func main() {
	var integer int = 100

	// int to float64
	var decimal float64 = float64(integer)

	// float64 to int (fractional part is discarded)
	var convertedInteger int = int(decimal)

	fmt.Println("Original integer:", integer)
	fmt.Println("Converted float:", decimal)
	fmt.Println("Converted integer:", convertedInteger)

	// Different integer types
	var small int8 = 100
	var large int64 = int64(small)

	fmt.Println("Small integer:", small)
	fmt.Println("Large integer:", large)

	// String to byte slice
	message := "Golang"
	bytes := []byte(message)

	fmt.Println("String:", message)
	fmt.Println("Bytes:", bytes)
	fmt.Println("Back to string:", string(bytes))
}
