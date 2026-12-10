package main

import "fmt"

func main() {
	number := 10

	fmt.Println("Initial:", number)

	number += 5
	fmt.Println("After +=:", number)

	number -= 3
	fmt.Println("After -=:", number)

	number *= 2
	fmt.Println("After *=:", number)

	number /= 4
	fmt.Println("After /=:", number)

	number %= 3
	fmt.Println("After %=:", number)
}
