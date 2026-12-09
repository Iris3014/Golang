package main

import "fmt"

func main() {
	isConnected := true
	isAvailable := false

	fmt.Println("Connected:", isConnected)
	fmt.Println("Available:", isAvailable)

	//boolean expressions

	age := 23
	fmt.Println("Is adult:", age >= 18)
	fmt.Println("Is teenager:", age < 18)

	//llogical operators
	fmt.Println("AND:", isConnected && isAvailable)
	fmt.Println("OR:", isConnected || isAvailable)
	fmt.Println("NOT:", !isConnected)
}
