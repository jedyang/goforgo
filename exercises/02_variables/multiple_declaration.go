package main

import "fmt"

func main() {
	// Declare multiple variables in a single var statement:
	// name with value "Alice"
	// age with value 30
	// city with value "Boston"
	// Use the var() block syntax

	var (
		name string = "Alice"
		age  int    = 30
		city string = "Boston"
	)

	fmt.Printf("Name: %s, Age: %d, City: %s\n", name, age, city)
}
