package main

import "fmt"

func main() {

	// ... Ellipsis
	// func functionName(param1 ...type1) returnType {
	// function body
	// }

	statement, total := sum("The sum of 1, 2, 3 is", 1, 2, 3)
	fmt.Println(statement, total)
}

// Variadic parameter phải đứng ở cuối danh sách tham số
// Một hàm chỉ có một variadic parameter
func sum(returnString string, nums ...int) (string, int) {
	total := 0
	for _, v := range nums {
		total += v
	}

	return returnString, total
}
