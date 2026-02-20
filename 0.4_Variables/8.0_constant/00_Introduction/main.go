package main

import "fmt"

// Shadow của instance
const a = 42

func main() {
	/*
		Một giá trị không thể bị thay đổi bởi chương trình được gọi là hằng số.
		Dữ liệu này chỉ có thể thuộc các kiểu boolean, số(integer, float hoặc complex) hoặc string.
		Giống như biến, hằng số giúp lưu trữ dữ liệu
		Giá trị của hằng số KHÔNG được phép ghi đè trong cùng 1 phạm vi
		Tên hằng nên được viết hoa (Ví dụ HOTEN). Điều này sẽ giúp phân biệt giữa HẰNG và BIẾN
		Có thể khai báo trong hàm hoặc ngoài hàm
	*/

	/*
		const CONSTNAME type = value
	*/

	const i int16 = 42
	fmt.Printf("%v, %T\n", i, i)

	// Gán lại cho hằng số a
	const a = 12
	fmt.Printf("%v, %T\n", a, a)

	// const initializer math.Sqrt(4) is not a constant
	// const ma = math.Sqrt(4)

	const COMTAM = "Cơm tấm"

	fmt.Println(COMTAM)
}
