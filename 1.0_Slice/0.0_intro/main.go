package main

import "fmt"

func main() {
	/*
		Slice trong bộ nhớ là một cấu trúc gồm 3 trường:

		- Một con trỏ đến mảng cơ sở
		- Độ dài của slice
		- Dung lượng của slice

		Slice có thể được truy cập bằng chỉ số và có độ dài được cung cấp bởi hàm len(). Chỉ số của mục trong slice có thể nhỏ hơn chỉ số của nó trong mảng cơ sở. Không giống như mảng, độ dài của slice có thể thay đổi trong khi thực thi chương trình, tối thiểu là 0 và tối đa là độ dài của mảng cơ sở, điều này có nghĩa là slice là một mảng có độ dài có thể thay đổi.

		Hàm tích hợp sẵn cap() được dùng để tính dung lượng tối đa của slice. Nó bằng độ dài của slice + độ dài của mảng nằm sau slice đó. Nếu s là slice, cap là kích thước của mảng từ s[0] đến cuối mảng. Độ dài của slice không bao giờ vượt quá dung lượng của nó, vì vậy câu lệnh sau luôn đúng cho slice s:

		1| 0 <= len(s) <= cap(s)

		https://tek4.vn/khoa-hoc/golang-tu-co-ban-den-nang-cao/slice
	*/

	var arr1 [6]int
	var slice1 []int = arr1[2:5] // item at index 5 not included!
	// load the array with integers: 0,1,2,3,4,5
	for i := 0; i < len(arr1); i++ {
		arr1[i] = i
	}
	// print the slice:
	for i := 0; i < len(slice1); i++ {
		fmt.Printf("Slice at %d is %d\n", i, slice1[i])
	} // 2, 3, 4

	fmt.Printf("The length of arr1 is %d\n", len(arr1))       // The length of arr1 is 6
	fmt.Printf("The length of slice1 is %d\n", len(slice1))   // The length of slice1 is 3
	fmt.Printf("The capacity of slice1 is %d\n", cap(slice1)) // The capacity of slice1 is 4

	fmt.Printf("Test: %v", slice1) // 2 3 4 cap nó là 4 vậy ta thử expand ra thêm

	// grow the slice:
	slice1 = slice1[0:4]
	for i := 0; i < len(slice1); i++ {
		fmt.Printf("Slice at %d is %d\n", i, slice1[i])
	}
	fmt.Printf("The length of slice1 is %d\n", len(slice1))   // The length of slice1 is 4
	fmt.Printf("The capacity of slice1 is %d\n", cap(slice1)) // The capacity of slice1 is 4
}
