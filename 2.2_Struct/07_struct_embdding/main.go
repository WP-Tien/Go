package main

import "fmt"

type person struct {
	name string
	age  int
}

type Employee struct {
	employeeInfo person // Embedded struct Named field
	// person // Embedded struct, anonymous field
	empId  string
	salary float64
}

func (p person) introduce() {
	fmt.Printf("Hi, I'm %s and I'm %d years old.\n", p.name, p.age)
}

func (e Employee) introduce() {
	fmt.Printf("Hi, I'm %s, Employee ID: %s, and I earn %.2f.\n", e.employeeInfo.name, e.empId, e.salary)
}

func main() {

	// Create an instance of Employee
	emp := Employee{
		// person: person{name: "John", age: 30},
		employeeInfo: person{name: "John", age: 30},
		empId:        "E001", salary: 50000,
	}

	// fmt.Println("Name:", emp.name) // Accessing the embedded struct field emp.person.name
	// fmt.Println("Age:", emp.age)
	fmt.Println("Name:", emp.employeeInfo.name)
	fmt.Println("Age:", emp.employeeInfo.age)
	fmt.Println("Emp ID:", emp.empId)
	fmt.Println("Salary:", emp.salary)
}
