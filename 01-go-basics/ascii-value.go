package main

import "fmt"

func main() {
	var ch byte

	fmt.Print("Enter a character: ")
	fmt.Scanf("%c", &ch)

	fmt.Println("Character:", string(ch))
	fmt.Printf("ASCII value: %d\n", ch)
}
