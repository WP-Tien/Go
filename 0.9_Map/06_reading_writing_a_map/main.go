package main

import "fmt"

func main() {
	totalWins := map[string]int{}
	totalWins["Oscar"] = 1
	totalWins["Lions"] = 2
	fmt.Println(totalWins["Oscar"])
	fmt.Println(totalWins["Lions"])

	totalWins["Kittens"]++ // default is 0, ++ = 1
	fmt.Println(totalWins["Kittens"])
	totalWins["Lions"] = 3
	fmt.Println(totalWins["Lions"])

	// Comma ok idiom
	m := map[string]int{
		"hello": 5,
		"world": 0,
	}

	// comma ok idiom
	v, ok := m["hello"] // true if has value
	fmt.Println(v, ok)

	v, ok = m["good bye"] // false
	fmt.Println(v, ok)
}
