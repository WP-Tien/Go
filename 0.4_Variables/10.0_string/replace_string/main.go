package main

import (
	"fmt"
	"strings"
)

func main() {
	/*
		Chúng ta có thể thay thế chuỗi cũ bằng chuỗi mới như sau:

		1| strings.Replace(str, old, new string, n int)

		Chúng ta có thể thay thế n chuỗi old trong str bằng chuỗi new. Hàm trả về một bản sao của str và nếu n là -1, tất cả các chuỗi khớp sẽ được thay thế.
	*/

	str := "Hello, Vincent how are you today?"
	strToReplace := "Ruby"

	result := strings.Replace(str, "Vincent", strToReplace, -1)

	fmt.Println(result)
}
