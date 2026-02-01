package main

import "fmt"

// defer trong Golang là từ khóa dùng để trì hoãn việc thực thi một hàm cho đến khi hàm chứa nó kết thúc (dù kết thúc bình thường hay do panic).
// Nó được dùng rất nhiều trong Go để đảm bảo các thao tác dọn dẹp (cleanup) luôn được thực hiện.

func main() {
	process(10)
}

func process(i int) {
	defer fmt.Println("Deferred i value:", i)
	defer fmt.Println("First deferred statement executed")
	defer fmt.Println("Second deferred statement executed")
	defer fmt.Println("Third deferred statement executed")

	i++
	fmt.Println("Normal execution statement")
	fmt.Println("Value of i:", i)
}

// Normal execution statement
// Value of i: 114
// Third deferred statement executed
// Second deferred statement executed
// First deferred statement executed
// Deferred i value: 10
