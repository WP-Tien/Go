package main

import (
	"fmt"
	"time"
)

func main() {

	duration := time.Duration(2) * (500 * time.Millisecond)

	fmt.Println(duration)
}
