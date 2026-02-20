package main

import (
	"fmt"
)

func main() {
	// For loop
	for i := 0; i <= 10; i++ {
		fmt.Println(i)
	}

	fmt.Println()

	// Cách 2
	i2 := 1
	for ; i2 <= 10; i2++ {
		if i2%2 == 0 {
			fmt.Println(i2)
		}
	}

	fmt.Println()

	// Cách 3
	// Khai báo nhiều biến cùng 1 lúc
	test1, test2 := 1, 2

	for test1 <= 10 {
		if test1%2 == 0 {
			fmt.Println(test1)
			fmt.Println(test2)
		}

		test1++
		test2++
	}

	fmt.Println()

	// For lòng nhau
	// Tạo nhãn Loop (label)

Loop:
	for i := 1; i <= 5; i++ {
		for j := 1; j <= 5; j++ {
			if i > 1 {
				break Loop // Break ra khoi~ nhan~ Loop
			}
			fmt.Println(i * j)
		}
	}

	fmt.Println()

	//// For qua array
	array := [4]int{1, 2, 3, 4}
	for i := 0; i < len(array); i++ {
		fmt.Println(array[i])
	}

	// Cach 2
	for index, value := range array {
		fmt.Println(index, value)
	}

	fmt.Println()

	//// For qua map
	m := map[string]int{
		"Ruby": 30,
		"Tom":  28,
		"Mike": 40,
	}

	for index, value := range m {
		fmt.Println(index, value)
	}

	fmt.Println()

	//// For qua String
	var s string = "Hello World"

	for index, value := range s {
		fmt.Println(index, string(value))
	}
}
