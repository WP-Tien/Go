package main

import (
	"fmt"
	"time"
)

func main() {
	// time.Sleep(time.Second)
	fmt.Println("Starting app.")
	timer := time.NewTimer(2 * time.Second)
	fmt.Println("Waiting for timer.c")
	fmt.Println("Waiting for timer.c")

	stopped := timer.Stop()

	if stopped {
		fmt.Println("Timer stopped")
	}

	timer.Reset(time.Second)
	fmt.Println("Timer reset")

	<-timer.C // blocking in nature
	fmt.Println("Timer expired")
}
