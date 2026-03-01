package main

func main() {
	// classic for loop style
	for i := 0; i < 10; i++ {
		println("Number:", i)
	}

	// for with range
	for i := range 4 {
		println(i)
	}

	// for infinite loop
	i := 1
	for {
		println("It will run infinitly")

		if i == 10 {
			break
		} else {
			i++
		}
		println(i)
	}
}
