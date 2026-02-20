package main

import (
	"fmt"
)

type Vertex struct {
	X int
	Y int
}

func main() {
	// v := Vertex{1, 2}
	// v.X = 4

	// fmt.Println(v.X)

	//// Point in Struct
	v := Vertex{1, 2}
	p := &v   // P point to v Struct
	p.X = 1e9 // 9 con so 0
	fmt.Println(v)
	fmt.Println(p)

	/*
		Neu khong co dau & ben v thi p va v la 2 bien khac nhau p.X thay doi thi v khong thay doi theo
	*/
}
