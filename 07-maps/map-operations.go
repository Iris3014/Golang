package main

import "fmt"

func main() {

	// Creating a map
	student := map[string]int{
		"Maths":   85,
		"Science": 90,
	}

	// Adding a new element
	student["English"] = 78
	fmt.Println("After Adding:", student)

	// Updating an element
	student["Maths"] = 95
	fmt.Println("After Updating:", student)

	// Checking whether a key exists
	marks, exists := student["Science"]

	if exists {
		fmt.Println("Science Marks:", marks)
	} else {
		fmt.Println("Subject not found")
	}

	// Checking a missing key
	_, exists = student["History"]

	if exists {
		fmt.Println("History exists")
	} else {
		fmt.Println("History does not exist")
	}

	// Deleting an element
	delete(student, "English")
	fmt.Println("After Deletion:", student)
}
