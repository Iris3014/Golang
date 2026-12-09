package main

import "fmt"

// Package-level variable
var company = "Cisco"

func displayCompany() {
	fmt.Println("Company:", company)
}

func main() {
	// Function-level variable
	name := "Shruti"

	fmt.Println("Name:", name)

	displayCompany()

	// Block-level variable
	if true {
		message := "Learning Go"
		fmt.Println(message)
	}

	// message cannot be accessed here
}
