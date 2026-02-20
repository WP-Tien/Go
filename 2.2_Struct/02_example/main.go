package main

import "fmt"

type person struct {
	name string
	age  int
	pet  string
}

func main() {

	// assign a struct
	bob := person{}

	julia := person{
		"Julia",
		40,
		"cat",
	}

	beth := person{
		age:  30,
		name: "Beth",
	}

	// A field in a struct is accessed with dotted notation:
	bob.name = "Bob"

	fmt.Println(bob)   // {Bob 0 }
	fmt.Println(julia) // {Julia 40 cat}
	fmt.Println(beth)  // {Beth 30 }

}

/*
Go doesn’t have classes, because it doesn’t have
inheritance This doesn’t mean that Go doesn’t have some of the
features of object-oriented languages, it just does things a little dif‐
ferently.
*/
