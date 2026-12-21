package main

import "fmt"

func main() {

	a := 10

	p := &a

	*p = 20

	fmt.Println("changing the value", a)

}
