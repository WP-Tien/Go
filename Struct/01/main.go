package main

import "fmt"

/*
STRUCT
*/
type Student struct {
	id   int
	name string
}

func main() {
	// named
	st1 := Student{
		id:   123,
		name: "Ryan",
	}

	fmt.Println(st1)

	fmt.Println(st1.id)
	fmt.Println(st1.name)

	st2 := Student{456, "Robin"}

	fmt.Println(st2)

	fmt.Println(st2.id)
	fmt.Println(st2.name)

	var st3 Student = struct {
		id   int
		name string
	}{
		777,
		"Bill",
	}

	fmt.Println(st3)
}
