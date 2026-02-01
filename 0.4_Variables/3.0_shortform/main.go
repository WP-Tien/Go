package main

func main() {
	/*
		Khi bỏ qua kiểu từ khoá var là không cần thiết. Vì vậy ta có thể viết như sau

		1| number := 5
		2| decision := true

		Kiểu của number và decision là int và bool được suy luận từ trình biên dịch. Đây là dạng được ưu tiên sử dụng, nhưng nó chỉ có thể được sử dụng trong hàm, không phải trong phạm vi gói.
		Toán tử (:=) tạo ra biến mới một cách hiệu quả; nó cũng được gọi là khai báo khởi tạo.

		1| var number = 5
		2| number := 20
		Điều này không được phép. Trình biên dịch sẽ báo lỗi: "no new variables on the left side of :=". Tuy ngiên, number = 20 thì được phép vì cùng một biến có thể nhận giá trị mới.
	*/
}
