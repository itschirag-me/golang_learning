package main

import "fmt"

// can be defined outside of the function
const age = 36

var name = "Chirag"

func main() {

	// cannot define outside of the function inside only
	gender := "Male"

	fmt.Println(name)
	fmt.Println(age)
	fmt.Println(gender)
}
