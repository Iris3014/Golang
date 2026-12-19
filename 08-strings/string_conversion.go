package main

import (
	"fmt"
	"strconv"
)

func main() {

	// String to integer
	strNumber := "100"

	number, err := strconv.Atoi(strNumber)

	if err == nil {
		fmt.Println("String to Integer:", number)
	}

	// Integer to string
	age := 24
	ageString := strconv.Itoa(age)

	fmt.Println("Integer to String:", ageString)

	// String to float
	strFloat := "45.67"

	floatNumber, err := strconv.ParseFloat(strFloat, 64)

	if err == nil {
		fmt.Println("String to Float:", floatNumber)
	}

	// Float to string
	price := 99.50
	priceString := strconv.FormatFloat(price, 'f', 2, 64)

	fmt.Println("Float to String:", priceString)
}
