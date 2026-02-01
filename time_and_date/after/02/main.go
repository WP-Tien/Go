package main

import (
	"fmt"
	"time"
)

type testTime struct {
	time time.Time
}

func (tt *testTime) test() {
	now := time.Now()

	fmt.Printf("%v, %v", tt.time, now.After(tt.time))
}

func main() {
	// Kiểm tra deadlines
	deadline := time.Now().Add(1 * time.Minute)

	if time.Now().After(deadline) {
		fmt.Println("Hết hạn!")
	} else {
		fmt.Println("Vẫn còn thời gian.")
	}

	////
	tt := testTime{}

	tt.test()
}
