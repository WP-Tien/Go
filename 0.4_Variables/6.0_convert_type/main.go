package main

import (
	"fmt"
	"strconv"
)

func main() {
	var z int = 29
	var i int = 30

	// Convert type
	var f float32 = float32(z)
	fmt.Printf("%v, %T", f, f) // 29, float32

	// Itoa stands for "integer to ASCII".
	fmt.Println()
	var s string = strconv.Itoa(i) // 30, string
	fmt.Printf("%v, %T", s, s)

	// More ext
	var x int = 10
	var y float64 = 30.2
	var z1 float64 = float64(x) + y
	var d int = x + int(y)

	fmt.Printf("%v, %T\n", z1, z1)
	fmt.Printf("%v, %T\n", d, d)
}
