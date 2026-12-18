package main

import "fmt"

func main() {

	// Creating a map
	student := map[string]int{
		"Maths":   85,
		"Science": 90,
		"English": 78,
		"History": 88,
	}

	// Finding the number of elements
	fmt.Println("Total Subjects:", len(student))

	// Iterating through the map
	fmt.Println("Student Marks:")

	for subject, marks := range student {
		fmt.Println(subject, ":", marks)
	}

	// Iterating through keys only
	fmt.Println("\nSubjects:")

	for subject := range student {
		fmt.Println(subject)
	}

	// Iterating through values only
	fmt.Println("\nMarks:")

	for _, marks := range student {
		fmt.Println(marks)
	}
}
