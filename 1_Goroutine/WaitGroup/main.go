package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg = sync.WaitGroup{}
	wg.Add(2) // chờ bao nhiu cái goroutine

	go func() {
		count("sheep")
		wg.Done()
	}()

	go func() {
		count("fish")
		wg.Done()
	}()

	wg.Wait() // chương trình chờ cho đến khi goroutine phát tín hiệu done, rồi chạy hàm bên dưới tiếp
	fmt.Println("Done")
}

func count(name string) {
	for i := 1; i <= 5; i++ {
		fmt.Println(name, i)
		time.Sleep(time.Second) // time sleep của goroutine của hàm count
	}
}
