package main

import (
	"fmt"
	"time"
)

func main() {
	now := time.Now()
	later := now.Add(10 * time.Second)

	fmt.Println("later.After(now):", later.After(now)) // true
	fmt.Println("now.After(later):", now.After(later)) // false
}
