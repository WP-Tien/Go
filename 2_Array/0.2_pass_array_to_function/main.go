package main

import "fmt"

func main() {
	/*
		Việc truyền các mảng lớn vào một hàm sử dụng rất nhiều bộ nhớ vì mảng được sao chép khi truyền nhưng nó (modify original). Có 2 cách để ngăn chặn điều này:

		Truyền một con trỏ đến mảng.
		Sử dụng một slice của mảng (chúng ta sẽ thảo luận về slice trong bài tiếp theo).
	*/
	array := [3]float64{7.0, 8.5, 9.1}
	x := Sum(&array) // Not the explicit address-of operator

	// to pass a pointer to the array
	fmt.Printf("The sum of the array is: %f", x)
}

func Sum(a *[3]float64) (sum float64) {
	for _, v := range *a { // dereferencing *a to get back to the array is not necessary
		sum += v
	}

	return
}
