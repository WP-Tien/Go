package main

import "fmt"

func main() {

	// Switch statement
	// switch expression {
	// 	case value1:
	// 		Code to be executed if expression equals value1
	// 	case value2:
	// 		Code to be executed if expression equals value2
	// 	case value3:
	// 		Code to be executed if expression equals value3
	// 	default:
	// 		Code to be executed if expression does not match any value
	// }

	monan := "Com"

	switch monan {
	case "Com", "Bun":
		fmt.Println("Hom nay an com")
	case "Chao":
		fmt.Println("Hom nay an chao")
	case "Pho":
		fmt.Println("Hom nay an pho")
	default:
		fmt.Println("Khong an gi ca")
	}
}
