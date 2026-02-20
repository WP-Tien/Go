package main

import "fmt"

// Khai báo nhiều cái biến
var (
	n int    = 10
	m int    = 20
	h string = "POE"
)

func main() {
	/*
		Biến là một vùng nhớ để lưu trữ 1 dữ liệu.
		Gía trị của biến có thể bị ghi đè.

		Giá trị có thể thay đổi bởi chương trình trong quá trình thực thi được gọi là biến. Cú pháp chung cho khai báo biến sử dụng từ khoá var là:

		1| var identifier type

		Ở đây, identifier(định danh) là tên biến và type là kiểu dữ liệu của biến. Type được viết sau identifier của biến.

		Khi một biến được khai báo, bộ nhớ trong Go được khởi tạo, có nghĩa là nó tự động chứa giá trị mặc định là zero hoặc nil tuỳ thuộc vào kiểu của nó. Ví dụ,

		- 0 cho int
		- 0.0 cho float
		- chuỗi rỗng ("") cho string
		- nil cho con trỏ (pointer)
		- zero cho struct
		- false cho bool
	*/

	var number int      // Khai báo một biến nguyên
	fmt.Println(number) // In ra 0

	var decision bool     // Khai báo một biến kiểu boolean
	fmt.Println(decision) // In ra false
}

/*
	// Default values
	// Numeric Types: 0
	// Boolean Types: false
	// String Types: ""
	// Pointer, slices, maps, functions, and structs: nil

	// ------ SCOPE ---------
*/
