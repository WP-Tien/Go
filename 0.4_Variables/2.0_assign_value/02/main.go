package main

import (
	"fmt"
	"math"
	"math/cmplx"
)

// variables
var i, j int = 1, 2

var (
	ToBe   bool       = false
	MaxInt uint64     = 1<<64 - 1
	z      complex128 = cmplx.Sqrt(-5 + 12i)
)

func main() {
	fmt.Println(math.Pi)
	fmt.Println()

	// Multiple result
	a, b := swap("hello", "world")
	fmt.Println(a, b)

	// Named return values
	fmt.Println(split(17))

	//// variables
	var c, python, java = true, false, "no!"
	fmt.Println(i, j, c, python, java)

	fmt.Printf("Type: %T Value: %v\n", ToBe, ToBe)
	fmt.Printf("Type: %T Value: %v\n", MaxInt, MaxInt)
	fmt.Printf("Type: %T Value: %v\n", z, z)

	//// Zero values
	var i2 int
	var f2 float64
	var b2 bool
	var s2 string

	fmt.Printf("%v %v %v %q\n", i2, f2, b2, s2)
}

// Multiple result
func swap(x, y string) (string, string) {
	return y, x
}

// Name return values
func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

/*
Go's Basic type are

bool

string

int int8 int16 int32 int64
uint uint8 uint16 uint32 uint64 // Ko nhan so am

byte // alias for uint8

rune // alias for int32
	// represents a Unicode code point

float32 float64

complex64 complex128
*/
