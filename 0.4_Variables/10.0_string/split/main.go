package main

import (
	"fmt"
	"strings"
)

func main() {
	/*
		Trên các khoảng trắng
		Hàm strings.Fields(s) tách chuỗi s thành các phần tử (field) dựa trên các điểm ngắt giữa các ký tự khoảng trắng liên tiếp và trả về slice []string chứa các chuỗi con của s hoặc một danh sách rỗng nếu s chỉ chứa khoảng trắng.

		Trên một ký tự hoặc chuỗi phân tách
		strings.Split(s, sep) hoạt động giống như Fields, nhưng phân tách chuỗi bằng sep. sep có thể là một ký tự phân tách (:, ;, ,, -, …) hoặc bất kỳ chuỗi phân tách sep nào.
	*/

	s := "test, test2, test3"
	slice := strings.Split(s, ",")

	fmt.Println(slice) // [test  test2  test3]
}
