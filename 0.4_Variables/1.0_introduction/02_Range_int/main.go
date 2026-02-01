package main

import (
	"fmt"
	"math"
)

func main() {
	// Range int8
	fmt.Println("Range int8")
	fmt.Println(math.MinInt8) // -128
	fmt.Println(math.MaxInt8) // 127

	// Range int16
	fmt.Println("Range int16")
	fmt.Println(math.MinInt16) // -32768
	fmt.Println(math.MaxInt16) // 32767

	// Range int32
	fmt.Println("Range int32")
	fmt.Println(math.MinInt32) // -2147483648
	fmt.Println(math.MaxInt32) // 2147483647

	// Range int64
	fmt.Println("Range int64")
	fmt.Println(math.MinInt64) // -9223372036854775808
	fmt.Println(math.MaxInt64) // 9223372036854775807
}
