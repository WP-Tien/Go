package main

import "fmt"

func main() {
	defer fmt.Println("Defer")
	panic("Chia cho mot so la 0")
	fmt.Println("Hello")
}
