package main

import "fmt"

func main() {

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
