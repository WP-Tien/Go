package main

import (
	"fmt"
	"sync"
)

/*
Các tài nguyên sử dụng chung giữa các goroutine
- Nên có 1 goroutine chuyên nhận và 1 goroutine chuyên để gửi
- không nên kết hợp gửi và nhận dễ bị rối ( không biết go routine nào gửi hay nhận )
*/

func main() {
	var wg = sync.WaitGroup{}
	ch := make(chan int)

	wg.Add(2)
	go func() {
		i := <-ch // từ channel lấy gì đó(số nguyên) gán về biến i, đứng chờ cái giá trị dc đưa vào để chạy tiếp
		fmt.Println(i)
		ch <- 27 // i gán xong thì tới ch gán 27
		wg.Done()
	}()

	go func() {
		ch <- 42 // Đưa vào channel một cái giá trị

		fmt.Println(<-ch)
		wg.Done()
	}()

	wg.Wait()
}
