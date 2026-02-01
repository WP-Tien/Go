package main

import "fmt"

func main() {
	// hàm ẩn danh đưa vào ngăn xếp chưa thực thi
	defer func() {
		if err := recover(); err != nil { // kiểm tra panic nào xảy ra, tập hợp panic vào biến err
			fmt.Println("Error: ", err)
		}
	}()

	panic("Chia cho mot so la 0")
	fmt.Println("Hello")
}
