package main

import (
	"fmt"
	"sync"
)

func main() {

	var wg = sync.WaitGroup{}
	ch := make(chan int, 50) // buffer không gian chứa phụ

	wg.Add(2)
	// Go routine nhận thì truyền giá trị vào hàm ẩn danh, ở đây là nhận vào 1 channel type int. Ví dụ:
	// receive-only type
	go func(ch <-chan int) {
		// for i := range ch { // duyệt qua slice, array, map, channel
		// 	fmt.Println(i)
		// }
		for {
			if i, ok := <-ch; ok {
				fmt.Println(i)
			} else {
				break
			}
		}
		wg.Done()
	}(ch)
	// Go routine chuyên dùng để gửi, gửi vào channel gì đó có là type int
	// send-only type
	go func(ch chan<- int) {
		ch <- 42
		ch <- 42  // sẽ được chứa trong không gian chứa phụ
		close(ch) // để tránh deadlock vòng lập, nghỉ gửi
		wg.Done()
	}(ch)

	wg.Wait()
}
