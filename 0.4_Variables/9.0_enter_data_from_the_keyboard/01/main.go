package main

import "fmt"

func main() {
	/*
		Trong Go, chúng ta có thể yêu cầu người dùng nhập dữ liệu từ bàn phím và gán nó cho một biến.
		Để nhận giá trị đầu vào từ bàn phím, chúng ta sử dụng gói 'fmt' và hàm 'Scan'
	*/

	var age int
	fmt.Println("Enter your age: ")
	fmt.Scan(&age) // & lấy dữ liệu của người dùng nhập và truyền vào biến age
	fmt.Println("Age is ", age)

	/*
		Tổng quát về hàm Scan()
		Hàm fmt.Scan trong ngôn ngữ Go (Golang) có định dạng tổng quát như sau:

		Scan(a ...any) (n int, err  error)

		Trong đó:
		-a ...any{}: Là danh sách các biến để nhận giá trị đầu vào từ bàn phím. Bạn có thể sử dụng bất kỳ kiểu dữ liệu nào cho danh sách này bằng cách đặt chúng như là các tham số của hàm. Ví dụ, để nhận một giá trị kiểu số nguyên và một giá trị kiểu chuỗi từ người dùng, bạn có thể sử dụng fmt.Scan(&integerValue, &stringValue).
		-(n int, err error): Là các giá trị trả về của hàm. n là số lượng biến đã được gán giá trị từ bàn phím thành công, và err là một giá trị lỗi (nếu có). Lưu ý rằng trong hầu hết các trường hợp, ta thường không cần quan tâm đến giá trị n, chỉ cần kiểm tra giá trị err để xác định xem việc nhập liệu có thành công hay không.
	*/

	var name string
	fmt.Print("Enter your age and name:")
	fmt.Scan(&age, &name)
	fmt.Println("Name is ", name)
}
