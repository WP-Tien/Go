package main

import (
	"fmt"
	"strings"
)

func main() {
	/*
		Hàm Count đếm số lần xuất hiện của chuỗi con str không trùng lặp trong s:

		1| strings.Count(s, str string) int
	*/

	var str string = "Hello, how is it going, Hugo?"
	var manyG = "gggggggggggggg"
	fmt.Printf("Number of H's in %s is: ", str)
	fmt.Printf("%d\n", strings.Count(str, "H")) // count occurences
	fmt.Printf("Number of double g's in %s is: ", manyG)
	fmt.Printf("%d\n", strings.Count(manyG, "gg")) // count occurences
}
