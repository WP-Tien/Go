package main

import (
	"fmt"
)

func main() {
	// Slice chia sẽ dữ liệu chung

	// [low : high : max]

	// Create a slice
	var x = make([]int, 0)

	x = append(x, 1, 2, 3, 4, 5, 6, 7, 8, 9)

	//
	y := x[1:5]   // [2 3 4 5]
	z := x[1:5:5] // [2 3 4 5]
	// Nếu như max = 4 thì error bung, tại vì cap bằng 3, 3 < len = 4 nên sai

	fmt.Println(x)
	fmt.Println(y)
	fmt.Println(z, len(z), cap(z))

	// Nếu hai slice dùng chung underlying array -> thay đổi trên slice này ảnh hướng slice

	arr := [4]int{1, 2, 3, 4}
	a := arr[1:3] // [2 3]
	b := arr[2:4] // [3 4]

	a[1] = 99
	fmt.Println(b[0]) // 99 ( cùng underlying array)
}
