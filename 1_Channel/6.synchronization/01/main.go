package main

import (
	"fmt"
	"time"
)

func main() {
	done := make(chan int)

	go func() {
		fmt.Println("Working...")
		time.Sleep(2 * time.Second)
		done <- 0
	}()

	<-done
	fmt.Println("Finished.")
}
