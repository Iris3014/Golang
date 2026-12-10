package main

import "fmt"

func main() {
	a := uint8(12)
	b := uint8(10)

	fmt.Printf("a = %08b\n", a)
	fmt.Printf("b = %08b\n", b)

	fmt.Printf("AND: %08b\n", a&b)
	fmt.Printf("OR: %08b\n", a|b)
	fmt.Printf("XOR: %08b\n", a^b)
	fmt.Printf("NOT: %08b\n", ^a)
	fmt.Printf("Left Shift: %08b\n", a<<1)
	fmt.Printf("Right Shift: %08b\n", a>>1)
	fmt.Printf("AND NOT: %08b\n", a&^b)
}
