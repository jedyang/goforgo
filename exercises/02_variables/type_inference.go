package main

import "fmt"

func main() {
	// : Use := to declare these variables with type inference:
	// language with value "Go"
	// version with value 1.21
	// isActive with value true
	language := "Go"
	version := 1.21
	isActive := true

	fmt.Printf("Language: %s %.2f, Active: %t\n", language, version, isActive)
}
