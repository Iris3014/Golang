package main

import "fmt"

func main() {

	var firstname, lastname = "Shruti", "Kamble"
	var age, experience = 24, 1
	country, city := "India", "Bangalore"

	var (
		company  = "Cisco"
		position = "Software Engineer"
		domain   = "Networking"
	)

	fmt.Println("Hello my name is", firstname, lastname)
	fmt.Println("I am", age, "years old and i have", experience, "years of experience")
	fmt.Println("I live in", city, country)
	fmt.Println("I work at", company, "as a", position, "in the field of", domain)

}
