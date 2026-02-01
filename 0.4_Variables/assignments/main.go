package main

import "fmt"

func main() {
	// Untyped constant
	const x = 10

	// All of the following assingnments are legal
	var y int = x
	var z float64 = x
	var d byte = x

	fmt.Println(y)
	fmt.Println(z)
	fmt.Println(d)

	// typed constant
	const typedX int = 10
	var test float64 = typedX // cannot use typedX (constant 10 of type int) as float64 value in variable declaration
}
