package main

import (
	"fmt"
	"reflect"
)

// Tên Struct viết hoa chữ đầu
type Student struct {
	age      int
	number   int
	name     string
	isMale   bool
	subjects []string
}

type People struct {
	name string
	age  int
}

type Student2 struct {
	People
	number  int `Maximum can't over 100` // tag trong struct
	subject []string
}

func main() {
	//// Struct
	// studentTein := Student{
	// 	number: 3,
	// 	name:   "Tein",
	// 	isMale: true,
	// 	subjects: []string{
	// 		"Math",
	// 		"English",
	// 		"Computer",
	// 	},
	// }

	studentTein := Student{}
	studentTein.age = 29
	studentTein.number = 3
	studentTein.name = "Vincent"
	studentTein.isMale = true
	studentTein.subjects = []string{"Math", "Computer", "English"}

	fmt.Println(studentTein)

	//// Khai báo inline
	studentTein2 := struct{ name string }{name: "Tien"}
	copyStudent := studentTein2 // &studentTein2
	copyStudent.name = "Copy"
	fmt.Println(studentTein2)
	fmt.Println(copyStudent)

	//// Struct trong struct
	studentRuby := Student2{}
	studentRuby.name = "Ruby"
	studentRuby.age = 29
	studentRuby.number = 3
	studentRuby.subject = []string{"Math", "Eng", "Com"}
	fmt.Println(studentRuby)

	//// Tag trong struct
	t := reflect.TypeOf(studentRuby)
	field, _ := t.FieldByName("number")
	fmt.Println(field)
}

/*
	Struct tập hợp của kiểu dữ liệu mà ta định nghĩa,
	tập hợp của các dữ liệu khác
*/
