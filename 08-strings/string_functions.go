package main

import (
	"fmt"
	"strings"
)

func main() {

	text := "  Welcome to Golang Programming  "

	// Convert to uppercase
	fmt.Println("Uppercase:", strings.ToUpper(text))

	// Convert to lowercase
	fmt.Println("Lowercase:", strings.ToLower(text))

	// Remove extra spaces from beginning and end
	fmt.Println("Trimmed:", strings.TrimSpace(text))

	// Check whether a string contains a word
	fmt.Println("Contains Go:", strings.Contains(text, "Go"))

	// Replace a word
	fmt.Println("Replace:", strings.ReplaceAll(text, "Golang", "Python"))

	// Split a string
	fruits := "Apple,Mango,Orange"
	fmt.Println("Split:", strings.Split(fruits, ","))

	// Check prefix and suffix
	fmt.Println("Has Prefix:", strings.HasPrefix(text, "  Welcome"))
	fmt.Println("Has Suffix:", strings.HasSuffix(text, "  "))
}
