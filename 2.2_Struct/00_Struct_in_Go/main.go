package main

import "fmt"

type rect struct {
	height int
	width  int
}

func main() {
	r := rect{height: 12, width: 20}
	fmt.Printf("Height:%d\nWidth: %d\n", r.height, r.width)
}

/*
	Go doesn't use the word "object". What you might think of as an object in another language is a struct in Go.
	To define a struct, use the type keyword followed by an identifier and then the struct keyword. Add any fields you want to describe the struct's state.
	The following example defines a structure for a rectangle called rect, sets initial values for its height and width properties, and then displays them to the user.

	Go không sử dụng từ "object". Những gì bạn có thể coi là một đối tượng trong ngôn ngữ khác là một struct trong Go.
    Để định nghĩa một struct, sử dụng từ khóa type theo sau là một tên định danh và sau đó là từ khóa struct. Thêm các trường bạn muốn để mô tả trạng thái của struct.
    Ví dụ sau đây định nghĩa một struct cho một hình chữ nhật có tên là rect, đặt giá trị ban đầu cho các thuộc tính chiều cao và chiều rộng của nó, sau đó hiển thị chúng cho người dùng.
*/
