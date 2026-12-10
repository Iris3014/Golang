package main

import "fmt"

func main() {
	isConnected := true
	hasValidSIM := true
	isBlocked := false

	fmt.Println("AND:", isConnected && hasValidSIM)
	fmt.Println("OR:", isConnected || isBlocked)
	fmt.Println("NOT:", !isConnected)

	// Short-circuit evaluation
	canConnect := isConnected && hasValidSIM && !isBlocked

	fmt.Println("Can Connect:", canConnect)
}
