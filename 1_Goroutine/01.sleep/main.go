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
