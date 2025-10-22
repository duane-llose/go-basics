package main

import "fmt"

var middleName string = "Cane"

func main() {
	// var age int
	// var name string = "John"
	// var name1 = "Jane"

	// count := 10
	// lastName := "Smith"

	middleName := "Mayor"

	// default values
	// numeric types: 0
	// boolean types: false
	// string type: ""
	// Pointers, slices, maps, function, and structs: nil

	// SCOPE
	// fmt.Println(firstName)
	fmt.Println(middleName)
	printName(middleName)
	fmt.Println(middleName)

}

func printName(middleName string) {
	firstName := "Michael"
	fmt.Println(firstName)
	fmt.Println(middleName)
	middleName = "Jordan"
	fmt.Println(middleName)

}
