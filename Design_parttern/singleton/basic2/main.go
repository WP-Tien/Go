package main

import (
	"fmt"
	"singleton/singleton"
)

func main() {
	s1 := singleton.GetInstance()
	s2 := singleton.GetInstance()

	if s1 == s2 {
		fmt.Println("Same instance")
	} else {
		fmt.Println("Different instances")
	}
}
