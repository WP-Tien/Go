package main

import "fmt"

func main() {
	// var a int = 12
	// var b *int = &a // * Con tro // point to a // khai bao vi tri o dia chi chua bien b

	// fmt.Println(a, b)
	// fmt.Println(a, *b) // Con tro b // read b through the pointer
	// *b = 32 // set b through the pointer
	// fmt.Println(a, *b)

	//// Array
	a := [3]int{1, 2, 3}
	b := a
	fmt.Println(a, b)
	a[1] = 9
	fmt.Println(a, b) // [1 9 3] [1 2 3]

	//// Slice
	a1 := []int{1, 2, 3}
	b1 := a1
	fmt.Println(a1, b1)
	a1[1] = 9
	fmt.Println(a1, b1) // [1 9 3] [1 9 3]

	//// Kiem tra dia chi
	fmt.Println(&a1[1], &b1[1]) // 0xc00011c068 0xc00011c068 // a1 va b1 tro ve cung 1 vi tri

	//// Struct
	// var a2 myStruct
	// a2 = myStruct{number: 10}
	// fmt.Println(a2) // {10}

	// con tro
	// var a2 *myStruct
	// a2 = &myStruct{number: 10}
	// fmt.Println(a2) // &{10}

	// gia tri mac dinh ban dau
	var a2 *myStruct
	fmt.Println(a2) // <nil>
	a2 = new(myStruct)
	fmt.Println(a2)           // &{0}
	(*a2).number = 20         // a.number = 20
	fmt.Println((*a2).number) // 20 // truy xuat vao doi tuong tren con tro va2 doi tuong dc tro den

	fmt.Println()
	// map nhu slice thay doi luon a va b
	var a3 = map[string]string{"Ruby": "FeMale", "Diana": "FeMale", "Vincent": "Male"}
	b3 := a3
	fmt.Println(a3, b3) //	map[Diana:Female Ruby:Female Vincent:Male] map[Diana:Female Ruby:Female Vincent:Male]
	a3["Diana"] = "Female"
	fmt.Println(a3, b3) // map[Diana:Female Ruby:Female Vincent:Male] map[Diana:Female Ruby:Female Vincent:Male]
}

type myStruct struct {
	number int
}
