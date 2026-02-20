// Generic với ràng buộc (constraint)
// Dùng interface làm constraint

package main

import "fmt"

type Number interface {
	int | int64 | float64
}

func Sum[T Number](a, b T) T {
	return a + b
}

func main() {
	fmt.Println(Sum(1, 2))     // 3
	fmt.Println(Sum(1.5, 2.5)) // 4

	// Sum("a", "b") // Báo lỗi
}
