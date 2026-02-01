package main

import "fmt"

func main() {
	a := 130
	b := 130
	// fmt.Println(findMax(&a, &b))
	// fmt.Println(a)

	// max := findMax2(a, b)
	// fmt.Println(*max)

	max2 := findMax3(a, b)
	fmt.Println(max2)

	////
	a2 := []int{1, 2, 3, 4, 5}
	sum := findSum(a2)
	fmt.Println(sum)

	sum2 := findSum2(1, 2, 3, 4, 5)
	fmt.Println(sum2)

	res, err := callDivide(4, 0)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(res)

	//// Ham an danh
	// dc khai bao trong ham khac
	func() {
		fmt.Println("Hello")
	}()

	//
	g := greeter{
		greeting: "Hello",
		name:     "Go",
	}

	g.greet()
}

func findMax(a, b *int) int {
	*a = 100
	if *a > *b {
		return *a
	}
	return *b
}

func findMax2(a, b int) *int {
	a = 100
	if a > b {
		return &a
	}
	return &b
}

// func findMax3(a, b int) int {
// 	max := -1
// 	if a > b {
// 		max = a
// 	} else {
// 		max = b
// 	}
// 	return max
// }

// cach 2 cua findMax3
func findMax3(a, b int) (max int) {
	if a > b {
		max = a
	} else {
		max = b
	}
	return
}

func findSum(a []int) (sum int) {
	for _, v := range a {
		sum += v
	}
	return
}

func findSum2(a ...int) (sum int) {
	for _, v := range a {
		sum += v
	}
	return
}

func callDivide(a, b int) (int, error) {
	result := 0
	if b == 0 {
		return 0, fmt.Errorf("Cannot devide by zero")
	}
	result = a / b
	return result, nil
}

type greeter struct {
	greeting string
	name     string
}

// Method
// (g greeter) doi tuong cua struct greeter
func (g *greeter) greet() {
	fmt.Println(g.greeting, g.name)
}
