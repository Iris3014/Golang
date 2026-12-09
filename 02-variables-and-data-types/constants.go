package main

import "fmt"

func main() {
	// String constant
	const company = "Cisco"

	// Integer constant
	const maxUsers = 1000

	// Floating-point constant
	const pi = 3.14159

	// Boolean constant
	const isEnabled = true

	fmt.Println("Company:", company)
	fmt.Println("Maximum Users:", maxUsers)
	fmt.Println("Pi:", pi)
	fmt.Println("Enabled:", isEnabled)

	// Grouped constants
	const (
		networkType = "5G"
		protocol    = "HTTP"
		port        = 8080
	)

	fmt.Println("Network:", networkType)
	fmt.Println("Protocol:", protocol)
	fmt.Println("Port:", port)
}
