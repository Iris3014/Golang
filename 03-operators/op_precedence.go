package main

import "fmt"

func main() {
	result1 := 10 + 5*2
	result2 := (10 + 5) * 2

	fmt.Println("Without Parentheses:", result1)
	fmt.Println("With Parentheses:", result2)

	result3 := 20 + 10/2
	fmt.Println("Division First:", result3)

	a := true
	b := false
	c := true

	result4 := a || b && c
	result5 := (a || b) && c

	fmt.Println("Logical Result 1:", result4)
	fmt.Println("Logical Result 2:", result5)
}
