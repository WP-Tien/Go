package main

import "fmt"

func main() {

	a := 10
	b := "golang"
	c := 4.17
	d := true
	e := "Hello"
	f := `Do you like my hat?`
	g := 'M'

	fmt.Printf("%T \n", a) // int
	fmt.Printf("%T \n", b) // string
	fmt.Printf("%T \n", c) // float64
	fmt.Printf("%T \n", d) // bool
	fmt.Printf("%T \n", e) // string
	fmt.Printf("%T \n", f) // string
	fmt.Printf("%T \n", g) // int32
}
