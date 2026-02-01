package main

import (
	"fmt"
	"strings"
)

func main() {

	/*
		Hàm ToLower trả về một bản sao của chuỗi s với tất cả các ký tự Unicode được ánh xạ sang kiểu chữ thường:

		1| strings.ToLower(s) string
		Để chuyển sang kiểu chữ in hoa:

		1| strings.ToUpper(s) string
	*/
	var orig string = "Hey, how are you George?"
	var lower string
	var upper string
	fmt.Printf("The original string is: %s\n", orig)
	lower = strings.ToLower(orig) // changing to lower case
	fmt.Printf("The lowercase string is: %s\n", lower)
	upper = strings.ToUpper(orig) // changing to upper case
	fmt.Printf("The uppercase string is: %s\n", upper)
}
