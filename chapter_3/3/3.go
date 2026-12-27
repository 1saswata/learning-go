package main

import "fmt"

func main() {
	type Employee struct {
		firstName, lastName string
		id                  int
	}
	e1 := Employee{"First", "Emp", 10}
	e2 := Employee{
		firstName: "Second",
		lastName:  "Emp",
		id:        11,
	}
	var e3 Employee
	e3.firstName = "Third"
	e3.lastName = "Emp"
	e3.id = 12
	fmt.Println(e1, e2, e3)
}
