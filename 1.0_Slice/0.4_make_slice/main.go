package main

import "fmt"

func main() {
	//// make co 3 tham so
	// tham so 2, 3 la` len, cap

	a := make([]int, 5) // len(a) = 5
	printSlice("a", a)

	b := make([]int, 0, 5) // len(b) = 0, cap(b) = 5
	printSlice("b", b)

	c := b[:2]
	printSlice("c", c)

	d := c[2:5]
	printSlice("d", d)

	// Hàm Make
	// xx := make([]int, 10)
	xx := make([]int, 0)
	fmt.Printf("xx = %v, %v, %v \n", xx, len(xx), cap(xx))
	xx = append(xx, 1)
	xx = append(xx, 2)
	xx = append(xx, 3)
	xx = append(xx, 4)
	xx = append(xx, []int{2, 3, 4, 5, 6}...)
	fmt.Printf("xx = %v, %v, %v", xx, len(xx), cap(xx))
}

func printSlice(s string, x []int) {
	fmt.Printf(" %s len=%d cap=%d %v\n", s, len(x), cap(x), x)
}
