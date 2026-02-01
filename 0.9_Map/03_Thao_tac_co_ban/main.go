package main

import "fmt"

func main() {
	studentNameAgeMap := map[string]int{ // kiểu dữ liệu key là string, value kiểu là int
		"Tein": 30,
		"Tom":  35,
		"Mike": 40,
	}

	fmt.Println(studentNameAgeMap)

	//// Hàm make
	studentNameAgeMap2 := make(map[string]int)
	studentNameAgeMap2 = map[string]int{
		"Tein": 30,
		"Tom":  35,
		"Mike": 40,
	}
	// fmt.Println(studentNameAgeMap2["Tein"]) // Lấy key map
	studentNameAgeMap2["Tein"] = 29
	delete(studentNameAgeMap2, "Mike")
	fmt.Println(studentNameAgeMap2)

	// Để xem key có tồn tại trong map thay chưa, truy suất giá trị đó sau khi xoá
	_, isExist := studentNameAgeMap2["Mike"] // optional return
	fmt.Println(isExist)                     // false

	//// Hàm len
	fmt.Println(len(studentNameAgeMap2))

	// Loop qua map
	for name, age := range studentNameAgeMap2 {
		fmt.Printf("%v: %v\n", name, age)
	}

}
