package main

import "fmt"

type Student struct {
	Name string
	Age  int
}

// Method with Student as receiver
func (s Student) Display() {
	fmt.Println("Name:", s.Name)
	fmt.Println("Age:", s.Age)
}

func main() {
	student := Student{
		Name: "Shruti",
		Age:  24,
	}

	student.Display()
}
