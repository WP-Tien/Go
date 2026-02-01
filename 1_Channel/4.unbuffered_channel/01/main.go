package main

import "fmt"

func main() {
	ch := make(chan string) // tạo unbuffered channel

	// Goroutine gửi dữ liệu
	go func() {
		fmt.Println("Goroutine: gửi dữ liệu vào channel...")
		ch <- "Hello from goroutine" // sẽ block cho đến khi có người nhận
		fmt.Println("Goroutine: đã gửi xong")
	}()

	// Nhận dữ liệu từ channel
	msg := <-ch
	fmt.Println("Main: nhận dữ liệu từ channel:", msg)
}

/*
	ch := make(chan string) là một unbuffered channel vì không chỉ định kích thước buffer.

	Khi goroutine gọi ch <- "Hello from goroutine", nó sẽ bị chặn cho đến khi hàm main gọi <-ch để nhận dữ liệu.

	Khi main gọi <-ch, goroutine mới tiếp tục và chương trình hoàn tất.
*/
