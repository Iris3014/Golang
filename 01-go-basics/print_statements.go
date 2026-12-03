package main

import "fmt"

func main() {

	name := "Iris"
	age := 23

	// printing using Println
	fmt.Println()
	fmt.Println("my name is", name, "and i am", age, "years old")

	//printing using print
	fmt.Print("hello \n")
	fmt.Print("world!")

	//printing with Printf
	fmt.Printf("my name is %s and i am %d years old", name, age)

}
