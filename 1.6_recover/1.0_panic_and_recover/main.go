package main

import "fmt"

func main() {

	safeDivide(10, 2)
	safeDivide(10, 0) // gây ra panic nhưng không làm crash chương trình

	fmt.Println("Chương trình vẫn tiếp tục chạy...")

}

func safeDivide(a, b int) {
	defer func() {
		// if r := recover(); r != nil {
		// 	fmt.Println("Recoverd from panic:", r)
		// }

		r := recover()
		if r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()

	fmt.Println("Kết quả:", a/b) // nếu b = 0 -> panic
}

/*
	Panic xảy ra khi chia cho 0.
	recover() trong hàm defer sẽ bắt panic và giúp chương trình tiếp tục chạy.
	Nếu không có recover(), chương trình sẽ bị dừng ngay lập tức.
*/
