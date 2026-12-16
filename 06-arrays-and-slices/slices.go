package main

import "fmt"

func main() {

	a := [5]int{1, 2, 3, 4, 5}

	var b []int = a[1:5]
	fmt.Println(b)
}
