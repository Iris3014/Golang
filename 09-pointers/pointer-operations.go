package main

import "fmt"

func main() {

	number := 20

	ptr := &number

	fmt.Println("the original value of the number is:", number)

	*ptr = 50

	fmt.Println("updated value", number)

	fmt.Println("pointer value", *ptr)

	var emptyPtr *int

	fmt.Println("Nil Pointer:", emptyPtr)

	if emptyPtr == nil {
		fmt.Println("Pointer is nil")
	}

}
