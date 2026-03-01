package main

import (
	"fmt"
	"time"
)

func main() {
	// Simple switch
	i := 5
	switch i {
	case 1:
		fmt.Println("One")
	case 2:
		fmt.Println("Two")
	case 3:
		fmt.Println("Three")
	case 4:
		fmt.Println("Four")
	case 5:
		fmt.Println("Five")
	default:
		fmt.Println("No number found")
	}

	// Multiple condition switch
	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("Weekend")
	default:
		fmt.Println("Working")
	}

	// Type switch
	whoAmI := func(i interface{}) {
		switch i.(type) {
		case bool:
			fmt.Println("It's bool value")
		case int:
			fmt.Println("It's int value")
		case string:
			fmt.Println("It's string value")
		default:
			fmt.Println("It;s something else")
		}
	}

	whoAmI(1)
	whoAmI(true)
	whoAmI("Hello")
	whoAmI(42.3)
}
