package main

import "fmt"

func main() {

	subtracker := func() func(int) int {

		countdown := 99

		return func(x int) int {
			countdown -= x
			return countdown
		}

	}()

	// Using the closure subtracter
	fmt.Println(subtracker(1))
	fmt.Println(subtracker(2))
	fmt.Println(subtracker(3))
	fmt.Println(subtracker(4))
	fmt.Println(subtracker(5))
}
