package main

import "fmt"

type Student struct {
	name string
	age  int
}

func main() {

	// Creating a struct
	student := Student{
		name: "Shruti",
		age:  24,
	}

	// Creating a pointer to struct
	ptr := &student

	fmt.Println("Original Student:", student)

	// Updating struct fields using pointer
	ptr.name = "Rahul"
	ptr.age = 25

	fmt.Println("Updated Student:", student)

	// Accessing struct using pointer
	fmt.Println("Name:", ptr.name)
	fmt.Println("Age:", ptr.age)
}
