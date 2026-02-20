package main

import "fmt"

type Student struct {
	id   int
	name string
}

func main() {
	// pointer to struct
	pointer := &Student{
		999,
		"Robin",
	}

	fmt.Println(&pointer)

	fmt.Println(pointer.id)
	fmt.Println(pointer.name)
}
