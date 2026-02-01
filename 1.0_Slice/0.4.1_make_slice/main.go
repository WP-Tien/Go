package main

import "fmt"

func main() {
	var x = []int{10, 20, 30}

	// Using […] makes an array. Using [] makes a slice.
	fmt.Println(x)

	var y = []int{1, 5: 4, 6, 10: 100, 15}
	fmt.Printf("%v, %T\n", y, y)

}
