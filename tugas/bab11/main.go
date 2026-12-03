package main

import "fmt"

func main() {
	fmt.Println("=====struct======")

	//1. Membuat struct
	fmt.Println("=====Membuat struct======")
	type Person struct {
		Name string
		Age  int
	}

	//membuat variabel struct
	fmt.Println("=====Membuat variabel struct======")
	var p1 Person
	p1.Name = "John"
	p1.Age = 30
	fmt.Println("Person 1:", p1)

	//2. Membuat struct dengan literal
	fmt.Println("=====Membuat struct dengan literal======")
	p2 := Person{Name: "Jane", Age: 25}
	fmt.Println("Person 2:", p2)

	//3. Membuat struct dengan pointer
	fmt.Println("=====Membuat struct dengan pointer======")
	p3 := &Person{Name: "Alice", Age: 28}
	fmt.Println("Person 3:", *p3)

	//5.struck dalam struck
	fmt.Println("=====struct dalam struct======")
	type Address struct {
		City    string
		Country string
	}
	type Employee struct {
		Name    string
		Age     int
		Address Address
	}

	e1 := Employee{
		Name: "Bob",
		Age:  35,
		Address: Address{
			City:    "New York",
			Country: "USA",
		},
	}
	fmt.Println("Employee 1:", e1)
}
