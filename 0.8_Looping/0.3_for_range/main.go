package main

import "fmt"

func main() {
	//
	evenVals := []int{2, 4, 6, 8, 10, 12}
	for i, v := range evenVals {
		fmt.Println(i, v)
	}

	// Ignore the key in a for-range loop
	for _, v := range evenVals {
		fmt.Println(v)
	}

	// If you want the key
	uniqueNames := map[string]bool{"Fred": true, "Raul": true, "Wilma": true}
	for k := range uniqueNames {
		fmt.Println(k)
	}

	/*
		Fred
		Raul
		Wilma
	*/
}
