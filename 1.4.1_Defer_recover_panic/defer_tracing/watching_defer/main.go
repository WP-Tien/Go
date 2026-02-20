package main

import "fmt"

func main() {
	/*
		Một cách nguyên thuỷ nhưng đôi khi khác hiệu quả để theo dõi luồng thực thi của chương trình là in ra thông báo khi đi vào và thoát khỏi một số hàm nhất định.
		Điều này có thể được thực hiện với 2 hàm sau đây:
		1| func trace(s string) { fmt.Println("entering:", s) }
		2| func untrace(s string) { fmt.Println("leaving:", s) }
	*/

	b()
}

func trace(s string) {
	fmt.Println("entering:", s)
} // entering func.

func untrace(s string) {
	fmt.Println("leaving:", s)
} // leaving func.

func a() {
	trace("a")
	defer untrace("a") // untracing via defer
	fmt.Println("in a")
}

func b() {
	trace("b")
	defer untrace("b") // untracing via defer
	fmt.Println("in b")
	a()
}
