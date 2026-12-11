package main

import "fmt"

func main() {
	network := "5G"

	switch network {

	case "2G":
		fmt.Println("second generation network")

	case "3G":
		fmt.Println("third generation network")

	case "4G":
		fmt.Println("fourth generation network")
	case "5G":
		fmt.Println("fifth generation network")
	case "6G":
		fmt.Println("sixth generation network")

	default:
		fmt.Println("unknown network!!")
	}
}
