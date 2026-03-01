package main

import (
	"fmt"
	"slices"
)

// Slice -> dynamic
// Most used construct in go
// + useful methods
func main() {
	// Uninitialized slice is nil
	var nums []int
	fmt.Println(nums == nil)

	// Make
	var nums2 = make([]int, 2, 5)

	// Capacity -> Maximum numbers of element can fit
	fmt.Println(cap(nums2)) // Capacity

	nums2 = append(nums2, 23)
	nums2 = append(nums2, 22)
	nums2 = append(nums2, 21)
	nums2 = append(nums2, 20)
	fmt.Println(nums2)
	fmt.Println(cap(nums2)) // Capacity -> increases 2x after reaching to the threashold

	// Copy slices
	nums3 := make([]int, len(nums2))

	copy(nums3, nums2)

	fmt.Println("Copied", nums3)

	// [0 0 23 22 21 20]
	fmt.Println(nums3[1:3]) // [0, 23]
	fmt.Println(nums3[1:6]) // [0, 23, 22, 21, 20]
	fmt.Println(nums3[:4])  // [0, 0, 23, 21]

	fmt.Println(slices.Equal(nums2, nums3)) // True
}
