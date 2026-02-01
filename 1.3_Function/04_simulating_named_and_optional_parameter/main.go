package main

import "fmt"

type MyFuncOps struct {
	FirstName string
	LastName  string
	Age       int
}

func MyFunc(opts MyFuncOps) {
	// do something here

	fmt.Println("test")
}

func main() {
	MyFunc(MyFuncOps{
		LastName: "Patel",
		Age:      50,
	})

	MyFunc(MyFuncOps{
		FirstName: "Joe",
		LastName:  "Smith",
	})
}
