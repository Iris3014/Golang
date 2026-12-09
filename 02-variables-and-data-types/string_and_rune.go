//A rune in Go represents a Unicode code point and is an alias for the int32 data type.

package main

import "fmt"

func main() {
	// String
	name := "Shruti Kamble"

	// Byte represents a single byte
	var letter byte = 'A'

	// Rune represents a Unicode code point
	var symbol rune = '世'

	fmt.Println("Name:", name)
	fmt.Println("Byte:", letter)
	fmt.Println("Rune:", symbol)

	fmt.Printf("Name type: %T\n", name)
	fmt.Printf("Byte type: %T\n", letter)
	fmt.Printf("Rune type: %T\n", symbol)

	// String operations
	message := "Learning Golang"

	fmt.Println("Message:", message)
	fmt.Println("Length in bytes:", len(message))
	fmt.Println("First byte:", message[0])
}
