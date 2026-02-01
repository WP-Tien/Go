package main

import (
	"fmt"
	"strings"
)

func main() {
	/*
		Hàm strings.Join(sl []string, sep string) trả về một chuỗi chứa tất cả các phần tử trong slice sl, được phân tách bằng sep:
	*/

	var slice []string
	slice = []string{"test1", "test2", "test3"}

	join := strings.Join(slice, ", ")
	fmt.Println(join)
}
