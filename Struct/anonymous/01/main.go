package main

import "fmt"

func main() {
	// anonymous struct
	var anonymous = struct {
		email string
		age   int
	}{
		"nguyenhuutien.it.3895@gmail.com",
		27,
	}

	fmt.Println(anonymous)
}
