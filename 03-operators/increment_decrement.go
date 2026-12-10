package main

import "fmt"

func main() {
	count := 10

	fmt.Println("Initial Count:", count)

	count++
	fmt.Println("After Increment:", count)

	count++
	fmt.Println("After Another Increment:", count)

	count--
	fmt.Println("After Decrement:", count)

	count--
	fmt.Println("Final Count:", count)
}
