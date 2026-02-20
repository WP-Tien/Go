package main

import (
	"fmt"
	"time"
)

func main() {

	go sayHello() // tạo goroutine
	fmt.Println("Main is running...")

	time.Sleep(time.Second)
}

func sayHello() {
	fmt.Println("Hello from goroutine")
}
