package main

import "time"

func main() {
	ch := make(chan int)

	go func() {
		close(ch)
		// close(ch) // panic: close of closed channel
	}()
	time.Sleep(time.Second)
}
