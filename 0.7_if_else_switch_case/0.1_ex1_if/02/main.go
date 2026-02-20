package main

import "fmt"

func main() {
	// diem := 7

	// if diem >= 8 {
	// 	fmt.Println("Diem lon hon 8")
	// } else {
	// 	fmt.Println("Diem khong lon hon 8")
	// }

	// fmt.Println("Out !")

	diem := 7

	if diem > 8 {
		fmt.Println("Hoc sinh gioi")
	} else if diem <= 8 && diem >= 6 {
		fmt.Println("Hoc sinh kha")
	} else if diem <= 5 && diem >= 3 {
		fmt.Println("Hoc sinh trung binh")
	} else {
		fmt.Println("Hoc sinh yeu")
	}
}
