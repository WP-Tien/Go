package main

import "fmt"

func main() {
	/*
	   	func Print[T any](v T) {
	   		fmt.Println(v)
	   	}

	   - T là type parameter
	   - any ≈ interface{} (chấp nhận mọi kiểu)
	*/

	Print("Hello") // Go có thể suy luận T = string
}

func Print[T any](v T) {
	fmt.Println(v)
}
