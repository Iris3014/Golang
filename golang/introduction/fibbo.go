package main

import "fmt"

func fib() func() int { //fib is the function which returns another function. the returned function takes zero arguments and returns an intger value.
	a, b := 0, 1 //variable declaration
	return func() int {
		a, b = b, a+b //ananlymous function dosent have function name and performs two operations and updates the both vaiables simultaneouly.
		return a
	}
}

func main() {
	f := fib()                           //fib executes variable a and b executes the anonymous function is returned and retuned function is assigned to f.
	fmt.Println(f(), f(), f(), f(), f()) //everytime update the valur of variables it returns the fibbonacci numbbers.
}
