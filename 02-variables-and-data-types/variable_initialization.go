package main

import "fmt"

func main() {
	//variable declaration and initialization
	var name string = "Shruti"
	//variable declaration and initialization with type inference
	var age = 24
	//variable declaration and initialization with short variable declaration
	city := "Pune"

	fmt.Println("hello my name is:", name)
	fmt.Println("my age is:", age)
	fmt.Println("i live in", city)
	//multiple variable declaration and initialization	and reassigning values
	age = 25
	city = "Bangalore"

	fmt.Println("my age is:", age)
	fmt.Println("i live in", city)

}
