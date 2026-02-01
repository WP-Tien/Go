package main

import "fmt"

func main() {
	m := map[string]int{
		"hello": 5,
		"world": 10,
	}
	delete(m, "hello")

	fmt.Println(m)
}
