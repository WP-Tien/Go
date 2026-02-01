package main

import "fmt"

// ==================== range over closed channel
func main() {
	ch := make(chan int)

	go func() {
		for i := range 5 {
			ch <- i
		}
		close(ch)
	}()

	for val := range ch {
		fmt.Println("Received:", val)
	}
}
