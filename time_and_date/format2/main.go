package main

import (
	"fmt"
	"time"
)

var week time.Duration // type Duration is int64

func main() {
	t := time.Now()                                             // Chúng ta khai báo biến t kiểu time và khởi tạo nó với thời gian hiện tại bằng time.Now().
	fmt.Println(t)                                              // in ra toàn bộ thời gian với định dạng mặc định
	fmt.Printf("%02d.%02d.%4d\n", t.Day(), t.Month(), t.Year()) // chúng ta chỉ định định dạng của t là dd.mm.yyyy.
	t = time.Now().UTC()
	fmt.Println(t)

	// Tiếp theo, chúng ta thêm tuần vào thời gian. Chúng ta khai báo biến week và khởi tạo nó với giá trị (60 * 60 * 24 * 7 * 1e9)
	// Chúng ta nhân với hệ số 1e9 để lấy thời gian theo nanosecond.
	// calculating times:
	week = 60 * 60 * 24 * 7 * 1e9 // must be in nanosec
	week_from_now := t.Add(week)  // chúng ta thêm week vào thời gian t. Sau khi in t, thay đổi có thể dễ dàng nhận ra do các tuần được thêm vào t.
	fmt.Println(week_from_now)

	// formating times:
	fmt.Println(t.Format(time.RFC822))         // thời gian được in ở định dạng RFC822, ví dụ: 30 Oct 19 11:34 UTC.
	fmt.Println(t.Format(time.ANSIC))          // thời gian được in ở định dạng ANSIC, ví dụ: Wed Oct 30 11:34:03 2019.
	fmt.Println(t.Format("02 Jan 2006 15:04")) // thời gian được in ở định dạng 02 Jan 2006 15:04, ví dụ: 30 Oct 2019 11:34.
	s := t.Format("2006 01 02")                // chúng ta tạo một định dạng (yyyy.mm.dd) và lưu nó vào biến s. Ở dòng tiếp theo, chúng ta in thời gian t ở định dạng mặc định và sau đó in ở định dạng đã chỉ định ở trên.
	fmt.Println(t, "=>", s)
}
