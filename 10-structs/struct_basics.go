package main

import "fmt"

//defining struct
type student struct {
	name string

	age int

	course string
}

func main() {

	student1 := student{

		name: "shruti",

		age: 24,

		course: "cs",
	}

	fmt.Println("student details", student1)

	fmt.Println("name of the student", student1.name)

	fmt.Println("age of the student is", student1.age)

	fmt.Println("course name is", student1.course)

}
