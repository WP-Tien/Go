package main

import (
	"fmt"
	"strings"
)

func main() {
	/*
		Hàm HasPrefix kiểm tra xem chuỗi s có bắt đầu bằng tiền tố prefix hay không

		1| strings.HasPrefix(s, prefix string) bool


		Hàm HasSuffix kiểm tra xem chuỗi s có kết thúc bằng hậu tố suffix hay không

		1| strings.HasSuffix(s, suffix string) bool
	*/
	var str string = "This is an example of a string"
	fmt.Printf("T/F? \nDoes the string \"%s\" have prefix %s? ", str, "Th")
	fmt.Printf("\n%t\n\n", strings.HasPrefix(str, "Th")) // Finding prefix

	fmt.Printf("Does the string \"%s\" have suffix %s? ", str, "ting")
	fmt.Printf("\n%t\n\n", strings.HasSuffix(str, "ting")) // Finding suffix
}
