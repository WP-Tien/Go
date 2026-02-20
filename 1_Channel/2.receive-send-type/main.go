package main

import (
	"fmt"
	"sync"
)

func main() {

	var wg = sync.WaitGroup{}
	ch := make(chan int)

	wg.Add(2)
	// Go routine nhận thì truyền giá trị vào hàm ẩn danh, ở đây là nhận vào 1 channel type int. Ví dụ:
	// receive-only type
	go func(ch <-chan int) {
		i := <-ch
		fmt.Println(i)
		wg.Done()
	}(ch)
	// Go routine chuyên dùng để gửi, gửi vào channel gì đó có là type int
	// send-only type
	go func(ch chan<- int) {
		ch <- 42
		wg.Done()
	}(ch)
	/*
		(ch) = “lấy channel ch ở ngoài, đưa vào cho goroutine dùng”
		Không có (ch) → hàm không nhận được channel
	*/

	wg.Wait()
}
