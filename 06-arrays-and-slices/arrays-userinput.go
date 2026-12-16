package main

import "fmt"

func main() {

	var size int

	fmt.Printf("enter the size of an array")
	fmt.Scan(&size)

	var a [100]int
	fmt.Println("enter", size, "elements of an array")

	for i := 0; i < size; i++ {
		fmt.Scan(&a[i])

	}
	fmt.Println("the array elements are:")
	for i := 0; i < size; i++ {
		fmt.Println(a[i])

	}

	fmt.Println("length of an array is:", len(a[:size]))
}
