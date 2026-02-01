package main

import "fmt"

func main() {
	/*
		Từ khóa defer cho phép ta trì hoãn việc thực thi một câu lệnh hoặc hàm cho đến khi hàm bao quanh (hàm gọi) nó kết thúc.
		Defer thực thi một cái gì đó (một hàm hoặc biểu thức) khi hàm bao quanh nó trả về.
		Điều này xảy ra sau mỗi lần trả về, kể cả khi trong quá trình thực thi hàm xảy ra lỗi, không chỉ là khi hàm kết thúc mà cả trước dấu }.
		Nhưng tại sao phải là sau mỗi lần trả về? Nguyên nhân vì bản thân câu lệnh return có thể là một biểu thức thực hiện điều gì đó thay vì chỉ trả về 1 hoặc nhiều biến.
	*/
	Function1()

	/*
		Nếu có nhiều lệnh defer trong hàm, chúng sẽ được thực thi theo thứ tự ngược lại với thứ tự chúng được gọi (như ngăn xếp hoặc LIFO),
		điều này có nghĩa là câu lệnh defer cuối cùng sẽ được thực thi đầu tiên và cứ như thế. Điều này được minh họa qua đoạn code sau
	*/
	fmt.Println()

	for i := 0; i < 5; i++ {
		defer fmt.Printf("%d ", i)
	}
	/*
		defer đảm bảo rằng một số tác vụ dọn dẹp được thực hiện trước khi trả về từ hàm, ví dụ:

		Đóng luồng file
		Mở khóa một tài nguyên đã khóa (mutex)
		In footer trong báo cáo
		Đóng kết nối cơ sở dữ liệu
		Câu lệnh defer giúp cho chương trình ngắn gọn và rõ ràng hơn.
	*/
}

func Function1() {
	fmt.Printf("In Function1 at the top\n")
	defer Function2() // function deferred, will be executed after Function1 is done.
	fmt.Printf("In Function1 at the bottom!\n")
}

func Function2() {
	fmt.Printf("Function2: Derred until the end of the calling function!")
}
