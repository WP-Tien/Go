package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Thiếu tham số! Dùng: go run main.go <value>")
		os.Exit(1)
	}

	fmt.Println("Tham số:", os.Args[1])
}
