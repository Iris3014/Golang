package main

import "fmt"

type Address struct {
	city    string
	state   string
	country string
}

type Student struct {
	name    string
	age     int
	address Address
}

func main() {

	// Creating a nested struct
	student := Student{
		name: "Shruti",
		age:  24,
		address: Address{
			city:    "Pune",
			state:   "Maharashtra",
			country: "India",
		},
	}

	// Printing student details
	fmt.Println("Student Name:", student.name)
	fmt.Println("Age:", student.age)

	// Accessing nested struct fields
	fmt.Println("City:", student.address.city)
	fmt.Println("State:", student.address.state)
	fmt.Println("Country:", student.address.country)
}
