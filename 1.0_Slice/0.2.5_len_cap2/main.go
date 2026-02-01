package main

import "fmt"

func main() {
	sli := []int{2, 5, 10}
	sli2 := sli
	sli2[1] = 20
	fmt.Printf("%d, %T\n", sli, sli)
	fmt.Printf("%d, %T\n", sli2, sli2)
	fmt.Println(len(sli2))
	fmt.Println(cap(sli2)) // capacity

	fmt.Println()

	//
	x := []int{2, 5, 10, 12, 45, 50}
	y := x[:]
	z := x[3:]
	i := x[:3]
	o := x[3:6]
	fmt.Printf("%v, %v, %v", x, len(x), cap(x))
	fmt.Printf(" %v, %v, %v", y, len(y), cap(y))
	fmt.Printf(" %v, %v, %v", z, len(z), cap(z))
	fmt.Printf(" %v, %v, %v", i, len(i), cap(i))
	fmt.Printf(" %v, %v, %v", o, len(o), cap(o))

}
