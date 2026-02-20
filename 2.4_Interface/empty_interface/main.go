package main

import "fmt"

func main() {
	var i interface{}
	describe(i)

	i = 42
	describe(i)

	i = "Vincent"
	describe(i)
}

func describe(i interface{}) {
	fmt.Printf("(%v, %T)\n", i, i)
}

/*
	interface()

	An empty interface may hold values of any type
	Empty interfaces are used by code that handles values of unknow type.
*/
