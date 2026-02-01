package main

import "fmt"

type Foo struct{}

func main() {
	// & trước struct sẽ tạo một pointer instance
	x := &Foo{}

	fmt.Printf("%v, %T\n", x, x)

	var y string
	z := &y

	fmt.Println(z)

	type person struct {
		FirstName  string
		MiddleName *string
		LastName   string
	}

	p := person{
		FirstName:  "Pat",
		MiddleName: stringp("Perry"),
		LastName:   "Peterson",
	}

	fmt.Println(*p.MiddleName)
}

func stringp(s string) *string {
	return &s
}
