package main

import (
	"fmt"
	"strings"
)

func main() {
	/*
		Hàm Repeat trả về một chuỗi mới gồm count bản sao của chuỗi s:

		1| strings.Repeat(s, count int) string
	*/

	var origS string = "Hi there! "
	var newS string
	newS = strings.Repeat(origS, 3) // Repeating origS 3 times
	fmt.Printf("The new repeated string is: %s\n", newS)
}
