package main

import "fmt"

func main() {
	student := make(map[string]int)

	student["english"] = 90
	student["history"] = 91
	student["art"] = 95

	fmt.Println("student marks:", student)

	fmt.Println("art marks", student["art"])
	fmt.Println("english marks", student["english"])

	//initializing map directly

	fruit := map[string]int{

		"apple":   10,
		"mango":   20,
		"avacado": 30,
	}

	fmt.Println("fruit", fruit)

}
