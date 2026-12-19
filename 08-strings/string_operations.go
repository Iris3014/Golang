package main

import "fmt"

func main() {

	first_name := "shruti"
	last_name := "kamble"

	//string concatination

	name := first_name + last_name

	fmt.Println("my name is", name)

	//finding string length

	fmt.Println("legth of string fisrt_name is:", len(first_name))

	//accessing charechters

	fmt.Println("accessing the charechter at 0 position", string(name[0]))

	//comparing sttring

	str1 := "golang"
	str2 := "golang"

	fmt.Println("string 1 and string 2 is", str1, str2)

	fmt.Println("comparining string 1 and string  2", str1 == str2)

	//checking if strings are different

	fmt.Println("checking is strings are not equal:", str1 != str2)

}
