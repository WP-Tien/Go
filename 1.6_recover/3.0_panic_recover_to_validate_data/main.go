package main

import "fmt"

func main() {
	mustPositive(10)
	mustPositive(-5)

	fmt.Println("Done")
}

func mustPositive(n int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recover:", r)
		}
	}()

	if n < 0 {
		panic("Giá trị phải lớn hơn hoặc bằng 0")
	}

	fmt.Println("Giá trị hợp lệ:", n)
}
