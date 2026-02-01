package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(2 * time.Second) // gửi signal mỗi 2 giây
	defer ticker.Stop()                       // quan trọng: tránh leak goroutine

	for i := 0; i < 5; i++ {
		t := <-ticker.C
		fmt.Println("Tick:", t.Format("15:04:05"))
	}
}

/*
	So sánh time.NewTicker vs time.Sleep vs time.After

	Hàm				Dùng để...										Lặp lại?			 Có channel?
	time.Sleep		Dừng trong khoảng thời gian						❌					❌
	time.After		Chờ rồi gửi 1 lần vào channel					❌					✅
	time.NewTicker	Gửi giá trị liên tục sau mỗi khoảng thời gian	✅					✅
*/

/*
	time.Newticker tạo ra một Ticker - một công cụ gửi tín hiệu đều đặn sau mỗi khoảng thời gian cố định
	ví dụ: mỗi 1 giây

	1| ticker := time.NewTicker(1 * time.Second)

	- ticker.C là một channel gửi time.Time mỗi khi khoảng thời gian đã trôi qua.
	- Bạn dùng <- ticker.C để chờ đến mốc thời gian tiếp theo


	Lưu ý quan trọng
	Phải gọi ticker.Stop() khi không còn dùng để tránh goroutine leak.
	Dùng select để dừng ticker đúng cách.
*/
