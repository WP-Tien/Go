package main

import "fmt"

func main() {
	// Create a nilmap
	var nilMap map[string]int
	fmt.Printf("%v, %T\n", nilMap, nilMap) // map[], map[string]int

	// We can use a := declaration to create a map variable by assigning it a map literal:
	totalWins := map[string]int{}
	fmt.Printf("%v, %T\n", totalWins, totalWins) // map[], map[string]int

	// A nonempty map literal looks like:
	teams := map[string][]string{
		"Orcas":   {"Fred", "Ralph", "Bijou"},
		"Lions":   {"Sarah", "Peter", "Billie"},
		"Kittens": {"Waldo", "Raul", "Ze"},
	}

	fmt.Printf("%v, %T\n", teams, teams)

	// If you know how many key-value pairs you intend to put in the map, but don’t know the exact values, you can use make to create a map with a default size:
	ages := make(map[int][]string, 10)
	fmt.Println(ages, len(ages)) // Maps created with make still have a length of 0, and they can grow past the initially specified size.
}
