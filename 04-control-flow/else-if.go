package main

import "fmt"

func main() {

	var marks int
	fmt.Print("enter your marks:")
	fmt.Scanln(&marks)
	if marks >= 90 {
		fmt.Println("Grade A")
	} else if marks >= 80 {
		fmt.Println("Grade B")
	} else if marks >= 70 {
		fmt.Println("Grade C")
	} else if marks >= 60 {
		fmt.Println("Grade D")
	} else if marks >= 50 {
		fmt.Println("Grade Fail")
	}
}
