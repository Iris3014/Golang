package main

import "fmt"

type Student struct {
	name  string
	marks int
}

// Function accepting a struct
func displayStudent(s Student) {
	fmt.Println("Name:", s.name)
	fmt.Println("Marks:", s.marks)
}

// Method with a pointer receiver
func (s *Student) updateMarks(newMarks int) {
	s.marks = newMarks
}

func main() {

	student := Student{
		name:  "Shruti",
		marks: 85,
	}

	// Passing struct to function
	displayStudent(student)

	// Updating struct using method
	student.updateMarks(95)

	fmt.Println("After Updating:")
	displayStudent(student)
}
