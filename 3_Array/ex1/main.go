package main

import "fmt"

func main() {
	var x = [...]int{1, 2, 3}

	fmt.Printf("%v, %T\n", x, x) // [1 2 3], [3]int

	var y = [3]int{1, 2, 3}

	fmt.Println(x == y) // true

	// Like most languages, arrays in Go are read and written using bracket syntax:
	x[0] = 10
	fmt.Println(x[2])
	fmt.Println(len(x))

}
