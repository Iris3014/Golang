package main

import "fmt"

func main() {
	isConnected := true
	hasValidSIM := true

	if isConnected {
		fmt.Println("Network connection detected.")

		if hasValidSIM {
			fmt.Println("SIM is valid.")
			fmt.Println("Access granted.")
		} else {
			fmt.Println("Invalid SIM.")
		}

	} else {
		fmt.Println("No network connection.")
	}
}
