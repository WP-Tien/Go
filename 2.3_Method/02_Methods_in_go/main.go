package main

import "fmt"

type Student struct {
	name string
}

// Define Method

// func (t Type) methodName(params) return { // body code }

// (t Type) => Receiver

// 1. Value Receiver
// 2. Pointer Receiver

func (s Student) getName() string {
	return s.name
}

// 1. Value receiver
func (s Student) changeName() {
	fmt.Printf("p2 = %p", &s)
	s.name = "Vincent"
}

// 1. Pointer receiver
func (s *Student) changeName2() {
	s.name = "Ruby"
}

func main() {
	student := &Student{"Rock"}

	fmt.Printf("p1 = %p", student)
	fmt.Println()

	student.changeName2()
	fmt.Println(student.name)
}
