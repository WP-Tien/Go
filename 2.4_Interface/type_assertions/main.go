package main

import "fmt"

func main() {
	var i interface{} = "hello"

	s := i.(string) // i interface value holds the concrete type T
	fmt.Println(s)

	s, ok := i.(string)
	fmt.Println(s, ok)

	f, ok := i.(float64) // 0 false
	fmt.Println(f, ok)

	f = i.(float64) // panic = stop program
	fmt.Println(f)
}

// https://go.dev/tour/methods/15
