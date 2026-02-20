package main

import "fmt"

func main() {
	/*
		Dạng 1
		Xác định kích thước n của mảng với [n]. Ví dụ:

		1| var arrAge = [5]int{18, 20, 15, 22, 16}
		2| var arr = [10]int{ 1, 2, 3 }

		Dạng 2
		Sử dụng cú pháp […], ví dụ:

		1| var arrLazy = [...]int{5, 6, 7, 8, 22}
		... cho biết trình biên dịch phải đếm số lượng phần tử để tính chiều dài của mảng. Tuy nhiên, [...]int không phải là một kiểu dữ liệu, vì vậy câu lệnh sau là không hợp lệ:

		Dạng 3
		Sử dụng cú pháp index: value. Ví dụ:
		(key bị giới hạn là số thứ tự, map thì key linh hoạt hơn)

		1| var arrKeyValue = [5]string{3: "Chris", 4: "Ron"}
	*/

	points := [3]int{1, 3, 4}
	fmt.Printf("%v, %T\n", points, points)

	points2 := [...]int{1, 2, 3, 4} // ... Cấp phát tự động
	fmt.Printf("%v, %T\n", points2, points2)

	// Assign value to array
	var points3 [3]int
	points3[0] = 9
	points3[1] = 9
	points3[2] = 5
	fmt.Printf("%v, %T\n", points3[2], points3)
	// len
	fmt.Println(len(points3))

	////
	fmt.Println()
	//
	aa := [3]int{2, 5, 10}
	bb := aa
	bb[1] = 20

	fmt.Println(aa)
	fmt.Println(bb)

	//
	aaa := [3]int{2, 10, 15}
	bbb := &aaa // &thay đổi giá trị của b thì a thay đổi theo
	bbb[1] = 99

	fmt.Println(aaa) // [2 99 15]
	fmt.Println(bbb) // &[2 99 15]
}

/*
	Khi đã biết trước giá trị của các phần tử (hoặc một số phần tử), ta có thể khởi tạo mảng một cách đơn giản hơn bằng cách sử dụng cú pháp { , ,} được gọi là hằng ký tự mảng (hoặc constructor) thay vì khởi tạo từng phần tử bằng cách sử dụng cú pháp [ ]=. Hãy xem một số dạng của hằng ký tự mảng).
*/
