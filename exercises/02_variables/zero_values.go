package main

import "fmt"

func main() {
	//  Declare these variables without assigning values:
	// name as string
	// count as int
	// active as bool
	// price as float64

	var name string
	var count int
	var active bool
	var price float64
	
	fmt.Printf("String: '%s', Int: %d, Bool: %t, Float: %.1f\n", name, count, active, price)
}
