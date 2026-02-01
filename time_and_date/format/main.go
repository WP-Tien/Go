package main

import (
	"fmt"
	"time"
)

func main() {
	/*
		Gói time cung cấp kiểu dữ liệu Time(được sử dụng như một giá trị) và chức năng để hiển thị và đo lường thời gian và ngày tháng.
		Chúng ta lấy thời gian hiện tại bằng cách sử dụng time.Now() và lấy các phần của thời gian bằng các phương thức t.Day(), t.Minute(), v,v,.. Bạn có thể tạo định dạng thời gian riêng của bạn như sau:
	*/
	t := time.Now()
	fmt.Printf("%02d.%02d.%4d\n", t.Day(), t.Month(), t.Year()) // 31.05.2025
	/*
		Kiểu Duration đại diện cho khoảng thời gian giữa hai thời điểm, có kiểu int64, được đo bằng đơn vị thời gian nhỏ nhất là nanosecond.
		Một hàm khá hữu ích khác là Since(t Time) trả về khoảng thời gian giữa thời điểm hiện tại và thời điểm t.
		Kiểu Location chuyển đổi thời gian cụ thể sang múi giờ được sử dụng tại thời điểm đó.
		UTC là viết tắt của Universal Coordinated Time - thời gian đồng bộ toàn cầu. Ngoài ra còn có hàm định sẵn Format với cú pháp sau:

		1| func (t Time) Format(s string) string

		Hàm này định dạng thời gian t thành một chuỗi theo định dạng được chỉ định trong chuỗi s. Định dạng này có thể là một số định dạng có sẵn như time.ANSIC hoặc time.RFC822. Bố cục chung của hàm Format sử dụng một chuỗi đại diện cho thời gian chuẩn để xác định định dạng của thời gian được đưa vào; hãy xem ví dụ sau để hiểu rõ hơn:
	*/

	t2 := time.Now().UTC()
	fmt.Println(t2.Format("02 Jan 2006 15:04")) // 31 May 2025 01:35
}
