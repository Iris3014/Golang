package main

import "fmt"

type employee struct {
	name string

	salary int

	department string
}

func main() {

	employee1 := employee{"noah", 100000, "networking"}

	fmt.Println("employee1", employee1)

	//creating a struct using a name field

	employee2 := employee{

		name: "iris",

		salary: 1500000,

		department: "IT",
	}

	fmt.Println("employee2", employee2)

	//updating the employee2 data

	employee2.salary = 180000000

	employee2.department = "networking"

	//updated details of employee2 are

	fmt.Println("employee2 updated details are", employee2)

}
