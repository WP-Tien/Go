/*
# iota bắt đầu từ 0
# Tăng lên 1 sau mỗi dòng const
# Reset về 0 mỗi khi gặp khối const mới
*/
package main

import "fmt"

const (
	a = iota // 0
	b = iota // 1
	c = iota // 2
)

func main() {
	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(c)
}
