package main

import "fmt"

func main() {
	intSet := map[int]bool{}
	vals := []int{5, 10, 2, 5, 8, 7, 3, 9, 1, 2, 10}

	// Loop through slice to set value for the map, tạo ra được 1 map không có key trùng và tất cả giá trị bằng true
	for _, v := range vals {
		intSet[v] = true
		// fmt.Println(v)
	}

	fmt.Println(vals)   // [5 10 2 5 8 7 3 9 1 2 10]
	fmt.Println(intSet) // map[1:true 2:true 3:true 5:true 7:true 8:true 9:true 10:true]
	fmt.Println(len(vals), len(intSet))

	fmt.Println(intSet[5])   // true
	fmt.Println(intSet[100]) // false

	if intSet[100] {
		fmt.Println("100 is in the set")
	}

}
