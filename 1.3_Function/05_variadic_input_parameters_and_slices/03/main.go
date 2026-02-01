package main

import "fmt"

/*
Go supports variadic parameters(tham số đa dạng). The variadic parameter must be
the last (or only) parameter in the input parameter list. You indicate(chỉ ra) it with three dots
(…) before the type. The variable that’s created within the function is a slice of the
specified type.
*/

// vals là variadic parameters
func addTo(base int, vals ...int) []int {
	out := make([]int, 0, 5)

	for _, v := range vals {
		out = append(out, base+v)
	}

	return out
}

func main() {
	fmt.Println(addTo(3))             // []
	fmt.Println(addTo(3, 2))          // [5]
	fmt.Println(addTo(3, 2, 4, 6, 8)) // [5 7 9 11]

	a := []int{4, 3}
	fmt.Println(addTo(3, a...)) // [7 6]
	fmt.Println(addTo(3, []int{1, 2, 3, 4, 5}...))
}
