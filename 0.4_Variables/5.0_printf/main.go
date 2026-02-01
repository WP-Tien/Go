package main

import "fmt"

var number int = 5 // number được khai báo bên ngàoi (phạm vi toàn cục)

func main() {
	/*
		func Printf(format string, list of variables to printed)
		format string có thể chứa một hoặc nhiều format-specifier (thành phần của chỉ thị định dạng). Một số thành phần chỉ thị định dạng phổ biến là:
		- %d : định dạng các giá trị số nguyên.
		- %s : định dạng các giá trị chuỗi.
		- %v : định dạng mặc định chung.
		- %q : includes escaping special characters and enclosing the string in double quotes.
		- %t : true/false
		- %T : type
		...
	*/

	var decision bool = true // decision được khai báo bên trong hàm (phạm vi cục bộ)
	fmt.Printf("Original Value of number: %d\n", number)
	number = 10 // reassigning the number
	fmt.Printf("New Value of number: %d\n", number)
	fmt.Printf("Value of decision: %t\n", decision)
}
