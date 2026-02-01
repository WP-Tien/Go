package main

import "fmt"

func main() {
	/*
	   Primitive Data Type
	    1. Boolean
	    2. Numerics
	       Interger
	       Float
	       Complex
	    4. Text
	       String
	       Byte -> UTF-8
	       Rune -> UTF-32
	*/

	//// Boolean
	// var a bool = true
	var a bool
	// a = 1 == 2 // false, bool
	// a = 1 != 2 // true, bool
	// a = 1 >= 2 // false, bool
	// a = 1 > 2 // false, bool
	// a = 1 <= 2 // true, bool
	a = 1 < 2 // true, bool
	fmt.Printf("%v, %T\n", a, a)

	//// Integer
	// signed integer nhóm có dấu int8 int16 int32 int64
	// unsigned integer nhóm không có dấu uint8 uint16 uint32 uint64
	var b int8 = 32
	fmt.Printf("%v, %T\n", b, b)

	fmt.Println()

	var x int8 = 1
	var y int8 = 9
	fmt.Printf("%v, %T\n", x+y, x+y)
	fmt.Printf("%v, %T\n", x-y, x-y)
	fmt.Printf("%v, %T\n", x/y, x/y)
	fmt.Printf("%v, %T\n", x*y, x*y)
	fmt.Printf("%v, %T\n", x%y, x%y)

	fmt.Println()

	var i int8 = 10                    // 1010
	var o int8 = 3                     // 0011
	fmt.Printf("%v, %T\n", i&o, i&o)   // 0010 = 2 # 11 = 1, 01 = 0, 00 = 0
	fmt.Printf("%v, %T\n", i|o, i|o)   // 1011 = 11 # 10 = 1, 11 = 1, 00 = 0
	fmt.Printf("%v, %T\n", i^o, i^o)   // 2 bit giống nhau 0, 2 bit khác nhau ra 1, 1001 = 9
	fmt.Printf("%v, %T\n", i&^o, i&^o) // 2 con 0 ra 1, còn lại 0, 0100 = 8

	fmt.Println()

	var z int8 = 8                     // 2 ^ 3 -> 0000 0100
	fmt.Printf("%v, %T\n", z<<3, z<<3) // xê dịch bit qua trái 3 bit // 2^3 * 2^3 = 2^6 // 0010 0000 = 64
	fmt.Printf("%v, %T\n", z>>3, z>>3) // xê dịch bit qua phải 3 bit // 2^3 / 2^3 = 2^0 // 0000 0001 = 1

	fmt.Println()

	//// Float
	// float32 float64
	var f float64 = 3.14
	f = 3.7e72 // e là 10 mũ => 3.710^(mũ72) = 3.7E72
	fmt.Printf("%v, %T\n", f, f)

	fmt.Println()

	//// Complex
	// complex64, complex128
	var co complex64 = 1 + 2i
	fmt.Printf("%v, %T\n", real(co), real(co)) // Phần thực là 1
	fmt.Printf("%v, %T\n", imag(co), imag(co)) // Phần ảo là 2

	var co2 complex64 = complex(5, 12) // Phần thực là 5, phần ảo là 12
	fmt.Printf("%v, %T\n", real(co2), real(co2))
	fmt.Printf("%v, %T\n", imag(co2), imag(co2))

	//// Text
	var he string = "Hello World"
	var vi string = " Vincent"
	fmt.Printf("%v, %T\n", he+vi, he+vi)

	var by []byte = []byte(he)
	fmt.Printf("%v, %T\n", by, by)

	var byt byte = 'H'
	fmt.Printf("%v, %T\n", string(byt), byt)

	var run rune = 'e'
	fmt.Printf("%v, %T\n", run, run)
}
