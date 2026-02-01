package main

import (
	"fmt"
	"strconv"
)

func main() {
	/*
		Gói strconv chứa một số biến để tính toán kích thước bit của kiểu int trên nền tảng mà chương trình chạy:

		1| strconv.IntSize
		Việc chuyển đổi một biến có kiểu dữ liệu bất kỳ sang chuỗi sẽ luôn hoạt động. Để chuyển đổi từ số sang chuỗi, chúng ta có hàm sau:

		1| strconv.Itoa(i int) string
		Hàm trên trả về chuỗi biểu diễn số nguyên i ở dạng thập phân. Tiếp theo, chúng ta có hàm:

		1| strconv.FormatFloat(f float64, fmt byte, prec int, bitSize int) string
		Hàm này chuyển đổi số thực dấu phẩy động 64-bit f thành chuỗi, theo định dạng fmt (có thể là 'b', 'e', 'f' hoặc 'g'), độ chính xác prec, với bitSize là 32 cho float32 hoặc 64 cho float64.

		Để chuyển đổi từ chuỗi sang số, chúng ta có hàm sau:

		1| strconv.Atoi(s string) (i int, err error)
		Hàm trên chuyển đổi chuỗi sang kiểu int. Tiếp theo, chúng ta có:

		1| strconv.ParseFloat(s string, bitSize int) (f float64, err error)
		Hàm này chuyển đổi chuỗi sang số thực dấu phẩy động 64-bit.

		Qua quan sát kiểu trả về, ta thấy các hàm này trả về 2 giá trị: giá trị đã được chuyển đổi (nếu có thể) và lỗi có thể xảy ra. Do đó, khi gọi một hàm như vậy, ta sử dụng dạng gán nhiều biến:

		1| val, err = strconv.Atoi(s)
		Việc chuyển đổi một chuỗi sang kiểu khác không phải lúc nào cũng hoạt động (như trong trường hợp của các hàm Atoi và ParseFloat ở trên). Do đó, chương trình sẽ đưa ra một lỗi thời gian chạy: parsing "...": invalid argument.
	*/

	var orig string = "666" // chúng ta khai báo chuỗi orig và khởi tạo chuỗi với giá trị 666
	var an int
	var newS string
	fmt.Printf("The size of ints is: %d\n", strconv.IntSize) // chúng ta tính toán kích thước của các số nguyên bằng cách sử dụng strconv.IntSize, kết quả là 64.
	an, _ = strconv.Atoi(orig)                               // converting to number
	fmt.Printf("The integer is: %d\n", an)
	an = an + 5
	newS = strconv.Itoa(an) // converting to string
	fmt.Printf("The new string is: %s\n", newS)
}
