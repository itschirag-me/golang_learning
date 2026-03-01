package main

import "fmt"

// Maps -> hash
func main() {

	// Create map

	m := make(map[string]int) // map[<keyType>]<valueType>

	m["age"] = 26

	fmt.Println(m["age"])

	clear(m)

	fmt.Println(m)

	newMap := map[string]int{"first": 1, "second": 2}

	fmt.Println(newMap)

	value, exists := newMap["first"]

	if !exists {
		fmt.Println("Doesn't exists")
	} else {
		fmt.Println("Exists with value", value)
	}
}
