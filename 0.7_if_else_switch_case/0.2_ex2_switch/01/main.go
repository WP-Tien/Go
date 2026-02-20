package main

import (
	"fmt"
)

func main() {
	m := map[string]int{
		"Ruby": 19,
		"Tom":  29,
	}

	if age, isExist := m["Ruby"]; isExist == true {
		fmt.Println(age)
	}

	fmt.Println("Vincent")
	fmt.Println()

	number := 90
	guess := 80
	if guess < 10 || guess > 100 {
		fmt.Println("Con so ban doan nho hon 10 hoac la lon hon 100")
	} else {
		if guess < number {
			fmt.Println("Con so muc tieu lon hon con so ban doan")
		} else if guess > number {
			fmt.Println("Con so muc tieu nho hon con so ban doan")
		} else if guess == number {
			fmt.Println("Ban da doan dung")
		}
	}

	//// Switch case
	number2 := 3
	switch number2 {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("Three")
	default:
		fmt.Println("Not others")
	}

	switch {
	case number2 <= 3:
		fmt.Println("Nho hon hoac bang 3")
		fallthrough // tiep tuc kiem tra nhung cases ben duoi
	case number2 <= 5:
		fmt.Println("Nho hon hoac bang 5")
		fmt.Println("Nho hon hoac bang 5")
		// break
		fmt.Println("Nho hon hoac bang 5")
		fmt.Println("Nho hon hoac bang 5")

	default:
		fmt.Println("Ko thuoc truong hop nao")
	}

	// interface
	var i interface{} = 1
	switch i.(type) {
	case int:
		fmt.Println("Kieu du lieu int")
	case float64:
		fmt.Println("Kieu du lieu float64")
	default:
		fmt.Println("Khong biet kieu du lieu")
	}
}
