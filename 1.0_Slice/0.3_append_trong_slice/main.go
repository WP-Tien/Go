package main

import "fmt"

func main() {
	var x []int
	x = append(x, 10)
	fmt.Println(x) // [10]

	var y = []int{1, 2, 3}
	y = append(y, 4)
	fmt.Println(y) // [1 2 3 4]

	x = append(x, y...)
	fmt.Println(x) // [10 1 2 3 4]
}
