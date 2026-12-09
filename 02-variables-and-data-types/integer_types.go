package main

import "fmt"

func main() {
	// Signed integers
	var a int = -100
	var b int8 = 100
	var c int16 = 1000
	var d int32 = 100000
	var e int64 = 1000000000

	// Unsigned integers
	var f uint = 100
	var g uint8 = 255
	var h uint16 = 5000
	var i uint32 = 100000
	var j uint64 = 1000000000

	fmt.Println("Signed Integers:")
	fmt.Println(a, b, c, d, e)

	fmt.Println("\nUnsigned Integers:")
	fmt.Println(f, g, h, i, j)

	// Architecture-dependent types
	fmt.Println("\nSize of int:", fmt.Sprintf("%T", a))
	fmt.Println("Size of uint:", fmt.Sprintf("%T", f))
}
