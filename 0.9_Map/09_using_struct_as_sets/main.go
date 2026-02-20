package main

import "fmt"

func main() {
	intSet := map[int]struct{}{}
	vals := []int{5, 10, 2, 5, 8, 7, 3, 9, 1, 2, 10}

	for _, v := range vals {
		intSet[v] = struct{}{}
	}

	fmt.Println(intSet) // map[1:{} 2:{} 3:{} 5:{} 7:{} 8:{} 9:{} 10:{}]

	if _, ok := intSet[5]; ok { // kiểm tra tồn tại intSet[5]
		fmt.Println("5 is in the set")
	}
}

/*
The disadvantage is that using a struct{} makes your code more
clumsy. You have a less obvious assignment, and you need to use
the comma ok idiom to check if a value is in the set:
*/
