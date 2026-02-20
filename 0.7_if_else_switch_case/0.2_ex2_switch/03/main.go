package main

import "fmt"

func main() {
	checkType(10)
	checkType(3.14)
	checkType("Hello")
	checkType(true)
}

func checkType(x interface{}) {
	switch x.(type) {
	case int:
		fmt.Println("It's an integer")
	case float64:
		fmt.Println("It's float")
	case string:
		fmt.Println("It's a string")
	default:
		fmt.Println("Unknow Type")
	}
}

/*
Interface{} là empty interface trong Go
Nó có thể nhận mọi kiểu dự liệu (int, float, struct, bool, struct, ...)
Vì vậy checkType có thể xử lý nhiều kiểu khác nhau

switch x.(type) – Type Switch
Đây gọi là type switch.
Nó dùng để kiểm tra kiểu dữ liệu thực sự của một biến interface tại runtime.
Chỉ dùng được với biến kiểu interface{}.
*/
