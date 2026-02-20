package main

import (
	"fmt"
	"time"
)

// recover chỉ hoạt động trong cùng goroutine đó, không bắt được panic của goroutine khác nếu không đặt ở bên trong nó.

func main() {
	go runSafe(func() {
		panic("Lỗi trong goroutine!")
	})

	time.Sleep(time.Second)
	fmt.Println("Main vẫn chạy bình thường")
}

func runSafe(f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Goroutine recovered:", r)
		}
	}()

	f()
}
