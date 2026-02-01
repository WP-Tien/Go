package main

import (
	"fmt"
	"strings"
)

func main() {

	/*
		Hàm Contains trả về true nếu chuỗi con substr có trong chuỗi s:

		1| strings.Contains(s, substr string) bool

		Chỉ số của chuỗi con hoặc ký tự trong chuỗi
		Hàm Index trả về chỉ số của ký tự str đầu tiên xuất hiện trong chuỗi s, hoặc -1 nếu str không có trong chuỗi s:

		1| strings.Index(s, str string) int

		Hàm LastIndex trả về chỉ số của ký tự str xuất hiện cuối cùng trong chuỗi s, hoặc -1 nếu str không có trong chuỗi s:

		1| strings.LastIndex(s, str string) int

		Nếu ch là một ký tự không phải ASCII, ta sử dụng:

		1| strings.IndexRune(s string, ch int) int.
	*/

	var str string = "Hi, I'm Marc, Hi."
	fmt.Printf("The position of the first instance of\"Marc\" is: ")
	fmt.Printf("%d\n", strings.Index(str, "Marc")) // Finding first occurence
	fmt.Printf("The position of the first instance of \"Hi\" is: ")
	fmt.Printf("%d\n", strings.Index(str, "Hi")) // Finding first occurence
	fmt.Printf("The position of the last instance of \"Hi\" is: ")
	fmt.Printf("%d\n", strings.LastIndex(str, "Hi")) // Finding last occurence
	fmt.Printf("The position of the first instance of\"Burger\" is: ")
	fmt.Printf("%d\n", strings.Index(str, "Burger")) // Finding first occurence

	fmt.Printf("%t", strings.Contains(str, "Marc")) // true
}
