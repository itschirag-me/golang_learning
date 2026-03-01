package main

import "fmt"

// Numbered sequence of specific length
func main() {
	var nums [4]int

	nums[0] = 1
	// Array length
	fmt.Println(nums[1])

	var names [3]string

	names[0] = "Chirag"
	fmt.Println(names)

	// To Declare in single line
	nums2 := [4]int{1, 2, 3, 4}

	fmt.Println(nums2)

	// 2d Array
	nums3 := [2][2]int{{2, 3}, {4, 5}}

	fmt.Println(nums3)
}
