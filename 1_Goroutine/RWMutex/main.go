package main

import (
	"fmt"
	"sync"
)

var wg = sync.WaitGroup{}
var counter = 0

var m = sync.RWMutex{} // Đồng bộ hoá lời gọi các goroutine

func main() {
	for i := 0; i < 10; i++ {
		wg.Add(2)
		m.RLock() // Khoá lại để đọc cái gì đó
		go sayHello()
		m.Lock() // khoá lại để ghi vô biến counter
		go increment()
	}
	wg.Wait()
}

func sayHello() {
	fmt.Printf("Hello #%v\n", counter) // <== counter
	m.RUnlock()
	wg.Done()
}

func increment() {
	counter++
	m.Unlock()
	wg.Done()
}
