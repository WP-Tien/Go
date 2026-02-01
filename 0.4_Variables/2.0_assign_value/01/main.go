package main

import "fmt"

func main() {
	/*
		Cung cấp một giá trị cho biến được gọi là gán giá trị.
		Biến được gán giá trị bằng toán tử gán (=) trong quá trình biên dịch.
		Tuy nhiên, một giá trị cũng có thể được tính toán hoặc thay đổi trong thời gian chạy. Khai báo và gán (khởi tạo) có thể được kết hợp trong một cú pháp chung:

		1| var identifier type = value

		Ở đây, value có thể là giá trị của kiểu type, hoặc thậm chí có thể là một biến của kiểu type hoặc là một biểu thức.
	*/

	var number int = 5       // Khai báo và khởi tạo một biến nguyên
	fmt.Println(number)      // In ra số 5
	var decision bool = true // Khai báo và khởi tạo một biến boolean
	fmt.Println(decision)    // In ra true

	// Các cách khai báo và gán giá trị
	//// Cách 1
	var i int
	i = 42

	//// Cách 2
	var z int = 50

	//// Cách 3 - more concise
	x := 11

	fmt.Println(i)
	fmt.Println(z)
	fmt.Println(x)
}
