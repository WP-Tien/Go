package main

import "fmt"

type rect struct {
	height int
	width  int
}

func (r rect) area() int {
	h := r.height
	w := r.width
	return h * w
}

func main() {
	r := rect{height: 12, width: 20}
	fmt.Printf("Height: %d\n", r.height)
	fmt.Printf("Width: %d\n", r.width)
	fmt.Printf("Area: %d\n", r.area())
}
