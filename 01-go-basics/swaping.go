package main

import "fmt"

func main() {
	var a, b int

	fmt.Print("enter first number:")
	fmt.Scanln(&a)
	fmt.Print("enter second number:")
	fmt.Scanln(&b)

	fmt.Println("first number before swapping is:", a)
	fmt.Println("second number before swapping is:", b)

	temp := a
	a = b
	b = temp
	fmt.Println("first number after swapping is:", a)
	fmt.Println("second number after swapping is:", b)

}
