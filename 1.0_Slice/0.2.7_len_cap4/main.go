package main

import "fmt"

func main() {
	// type, len, cap
	x := make([]int, 5)

	fmt.Printf("%v, %T\n", x, x) // [0 0 0 0 0], []int

	// The 10 is placed at the end of the slice
	x = append(x, 10)
	fmt.Println(x) // [0 0 0 0 0 10]

	y := make([]int, 5, 10)
	fmt.Println(y, len(y), cap(y))

	// You can also create a slice with zero length, but a capacity that’s greater than zero:
	z := make([]int, 0, 10)
	fmt.Println(z, len(z), cap(z))
	// In this case, we have a non-nil slice with a length of 0, but a capacity of 10. Since the
	// length is 0, we can’t directly index into it, but we can append values to it:
	z = append(z, 5, 6, 7, 8, 9, 10)
	fmt.Println(z, len(z), cap(z))
}
