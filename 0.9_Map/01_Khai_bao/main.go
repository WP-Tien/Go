package main

import "fmt"

func main() {
	// var mapVariable map[keyType]valueType
	// mapVariable = make(map[keyType]valueType)

	// using a Map literal
	// mapVariable = map[keyType]valueType{
	// key1: value1,
	// key2: value2,
	// }

	// 1. Khai báo map với kiểu dữ liệu xác định cho khoá và giá trị
	var m1 map[string]int // m là map với khoá là string và giá trị là int
	fmt.Println(m1)

	// 2. Khởi tạo map khi khai báo:
	// Để tránh lỗi nil khi sử dụng map, bạn cần khởi tạo nó:
	m := make(map[string]int)
	fmt.Println(m)

}
