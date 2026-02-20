package main

import (
	"fmt"
	"time"
)

func main() {
	go count("sheep")
	go count("fish")
	time.Sleep(time.Second * 2) // time sleep của goroutine của hàm main
}

func count(name string) {
	for i := 1; i <= 5; i++ {
		fmt.Println(name, i)
		time.Sleep(time.Second) // time sleep của goroutine của hàm count
	}
}

/*
time.Sleep trong count khác gì time.Sleep trong main?

Vị trí					Tác dụng
time.Sleep trong count	Chỉ làm goroutine đó ngủ
time.Sleep trong main	Giữ chương trình sống
*/
