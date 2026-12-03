package main

import "fmt"

func main() {

	var a, b int

	fmt.Print("enter first number:")
	fmt.Scanln(&a)

	fmt.Print("enter second number:")
	fmt.Scanln(&b)
  
	sum := a + b
	fmt.Println("sum of", a, "and ", b , "is", sum)
}