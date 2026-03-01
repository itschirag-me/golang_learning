package main

import "fmt"

// Range -> For Iterating over data structures
func main() {

	nums := []int{1, 2, 3, 4, 5, 6}

	for _, num := range nums {
		fmt.Println("Printing nums array", num)
	}

	fmt.Println("----------------------")

	for idx, num := range nums {
		fmt.Println("Printing Value:", num, "Index:", idx)
	}

	info := map[string]string{"name": "Chirag", "gender": "Male", "city": "Delhi"}

	fmt.Println("----------------------")

	for k, v := range info {
		fmt.Println("Key", k, "Value", v)
	}

	fmt.Println("----------------------")

	for i, c := range "Chirag" {
		fmt.Println("Index:", i, "Unicode", c, "Char", string(c))
	}
}
