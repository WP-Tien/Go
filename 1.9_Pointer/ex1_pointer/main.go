package main

import "fmt"

func main() {
	x := 10
	var pointerToX *int
	pointerToX = &x

	fmt.Println(pointerToX)

	var y = new(int)
	fmt.Println(y == nil) // false
	fmt.Println(*y)       // 0
}
