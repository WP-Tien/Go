package main

import "fmt"

func main() {
	ch := make(chan int)

	go func() {
		ch <- 9 // Blocking until the value is received
		fmt.Println("Send value")
	}()

	value := <-ch // Blocking until a value is sent
	fmt.Println(value)
}
