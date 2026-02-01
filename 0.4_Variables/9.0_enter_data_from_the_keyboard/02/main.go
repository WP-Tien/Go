package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	// var hoten string
	// fmt.Println("Please enter your name: ")
	// fmt.Scan(&hoten)
	// fmt.Println("Your name:", hoten)

	var hoten string
	fmt.Print("Please enter your name: ")
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		hoten = scanner.Text()
	}
	fmt.Println("Your name: ", hoten)
}
