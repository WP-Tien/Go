package main

import (
	"fmt"
	"time"
)

func main() {
	// ========== blocking on receive only if the buffer is empty
	ch := make(chan int, 2)

	go func() {
		time.Sleep(2 * time.Second)
		ch <- 1
	}()

	fmt.Println("Value: ", <-ch)
	fmt.Println("End of program.")
}
