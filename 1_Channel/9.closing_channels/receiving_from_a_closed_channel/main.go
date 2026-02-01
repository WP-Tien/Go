package main

import "fmt"

// Receiving from a closed channel
func main() {
	ch := make(chan int)
	close(ch)

	val, ok := <-ch
	if !ok {
		fmt.Println("Channel is closed")
		return
	}
	fmt.Println(val)
}
