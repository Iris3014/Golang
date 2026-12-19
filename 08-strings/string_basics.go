package main

import "fmt"

func main() {

	//declaring string

	var name string

	name = "shruti"
	city := "bangalore"
	fmt.Println("my name is", name)
	fmt.Println("i live in", city)

	//accessing individual charechter
	fmt.Println("first charechter", string(name[0]))
	fmt.Println("second charechter", string(name[1]))

	//multiline string example

	message := "welcome to go programming"

	fmt.Println("we got one message for you:\n", message)

}
