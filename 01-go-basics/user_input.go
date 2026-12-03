package main

import "fmt"

func main() {

	var name string
	var age int

	fmt.Print("enter your name:")
	fmt.Scanln(&name)

	fmt.Print("enter your age:")
	fmt.Scanln(&age)

	fmt.Println("my name is", name, "and i am", age, "years old")

}
