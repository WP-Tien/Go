package main

import "fmt"

var number int = 5 //  Number được khai báo bên ngoài (có phạm vi toàn cục)

func main() {
	/*
		Phạm vi của biến chỉ định vị trí trong chương trình mà biến có thể được truy cập và sử dụng. Trong ngôn ngữ lập trình, có hai loại phạm vi truy cập chính:
		- Phạm vi toàn cục
		- Phạm vi cục bộ

		Phạm vi toàn cục
		Phạm vi mà các biến được khai báo có thể được truy cập từ bất kỳ nơi náo chương trình (nói cách khác, ở cấp độ cao nhất) được gọi là phạm vi toàn cục. Phạm vi toàn cục còn được gọi là phạm vi gói vì các biến thuộc phạm vi này có thể được sử dụng và truy cập trong tất cả các file nguồn của gói

		Phạm vi cục bộ
		Phạm vi các biến được khai báo bên trong một hàm được gọi là phạm vi cục bộ. Chúng chỉ được sử dụng và truy cập bên trong hàm đó; điều tương tự cũng áp dụng cho tham số và biến trả về của hàm.
		Nói đơn giản, trong hầu hết các trường hợp, bạn có thể hiểu phạm vi là một khối lệnh (được bao quoanh bởi cặp dấu ngoặc {}) mà trong đó biến được khai báo.
	*/

	var decision bool = true // decision được khai báo bên trong hàm (có phạm vi cục bộ)
	fmt.Println("Original Value of number: ", number)
	number = 10 // reassigning the number
	fmt.Println("New Value of number: ", number)
	fmt.Println("Value of decision: ", decision)
}
