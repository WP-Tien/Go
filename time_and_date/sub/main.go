package main

import (
	"fmt"
	"time"
)

func main() {
	now := time.Now()
	later := now.Add(500 * time.Millisecond)

	elapsedTime := now.Sub(later)

	fmt.Printf("%v", elapsedTime)
}
