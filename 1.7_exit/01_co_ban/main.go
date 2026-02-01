package main

import (
	"fmt"
	"os"
)

func main() {
	defer fmt.Println("Dòng này sẽ không chạy")

	fmt.Println("Thoát chương trình...")
	os.Exit(1) // Thoát chương trình ngay lập tức
}
