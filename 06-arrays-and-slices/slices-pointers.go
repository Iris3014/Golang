package main

import "fmt"

func main() {

	names := [5]string{
		"apple",
		"grapes",
		"banana",
		"avacado",
		"papaya",
	}
	fmt.Println(names)

	a := names[1:5]
	b := names[3:5]
	fmt.Println(a, b)
	b[0] = "XXX"
	fmt.Println(a, b)
	fmt.Println(names)
}
