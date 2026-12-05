package main

import "fmt"

func main() {
	var principal, rate, time float64

	fmt.Print("Enter principal amount: ")
	fmt.Scan(&principal)

	fmt.Print("Enter rate of interest: ")
	fmt.Scan(&rate)

	fmt.Print("Enter time in years: ")
	fmt.Scan(&time)

	simpleInterest := (principal * rate * time) / 100

	fmt.Printf("Simple Interest: %.2f\n", simpleInterest)
}
