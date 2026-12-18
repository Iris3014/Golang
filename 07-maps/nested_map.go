package main

import "fmt"

func main() {

	// Creating a nested map
	students := map[string]map[string]int{

		"Shruti": {
			"Maths":   85,
			"Science": 90,
		},

		"Rahul": {
			"Maths":   78,
			"Science": 88,
		},
	}

	// Printing the complete map
	fmt.Println("Student Records:", students)

	// Accessing nested map elements
	fmt.Println("Shruti's Maths Marks:", students["Shruti"]["Maths"])

	// Adding a new subject
	students["Shruti"]["English"] = 95

	// Updating marks
	students["Rahul"]["Maths"] = 82

	// Printing updated records
	fmt.Println("Updated Records:", students)
}
