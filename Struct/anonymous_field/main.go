package main

import "fmt"

func main() {
	// anonymous fields
	type NoName struct {
		string
		int
	}

	n := NoName{"Nguyen Huu Tien", 9999}
	fmt.Println(n)
}
