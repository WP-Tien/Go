package main

import "fmt"

func main() {
	// 1. Tạo từ array
	arr := [5]int{1, 2, 3, 4, 5}
	sl := arr[1:4] // [2 3 4]
	fmt.Println(sl)
	fmt.Printf("%T", sl)

	// // 2. Tạo trực tiếp bằng []type{...}
	// sl2 := []int{10, 20, 30}
	// fmt.Println(sl2)

	// // 3. Dùng make
	// sl4 := make([]int, 3) // length = 3, capacity = 3
	// fmt.Println(sl4)
	// sl5 := make([]int, 3, 5) // length = 3, capacity = 5
	// fmt.Println(sl5)

	// // 4. Append trong slice
	// // append giúp mở rộng slice; khi capacity không đủ, Go tạo mảng mới.
	// sl6 := []int{1, 2}
	// sl7 := append(sl6, 3) // [1 2 3]

	// fmt.Println(sl7)
	// // Nếu append vượt capacity:
	// // . Go cấp phát mảng mới lớn hơn.
	// // . Copy dữ liệu cũ sang.

	// // 5. Copy slice
	// src := []int{1, 2, 3}
	// dst := make([]int, len(src))
	// copy(dst, src)

	// fmt.Println(dst)
}
