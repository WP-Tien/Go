package main

import "fmt"

func main() {
	// Khoi tao map khi khai bao
	m := make(map[string]int)
	// 1. Thêm cặp khoá-giá trị vào map:
	m["apple"] = 5
	m["banana"] = 3

	fmt.Println(m)

	// 2. Truy xuất giá trị theo khoá:
	value := m["apple"] // Trả về giá trị của khoá "apple"
	fmt.Println(value)  // In ra: 5

	// 3. Kiểm tra sự tồn tại của khoá trong map:
	value, ok := m["apple"]
	if ok {
		fmt.Println("Giá trị:", value) // Nếu khoá tồn tại
	} else {
		fmt.Println("Không tìm thấy khoá")
	}

	// 4. Xoá một phần tử khỏi map:
	delete(m, "banana") // Xoá khoá "banana"

	fmt.Println(m)

	// 5. Lặp qua các phần tử trong map:
	for key, value := range m {
		fmt.Println(key, value)
	}
}
