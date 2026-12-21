package main

import "fmt"

func main() {

	a := 10

	var p *int = &a

	fmt.Println("value of pointer", a)

	fmt.Println("adddress of pointer", p)

	fmt.Println("Pointer value", *p)
}
