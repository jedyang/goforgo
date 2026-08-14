package main

import "fmt"

func main() {
	// Declare variables with explicit types:
	// name as string with value "Go"
	// version as float64 with value 1.21
	// isOpen as bool with value true
	// users as int with value 1000000

    var name string = "Go"
    var version float64 = 1.21
    var isOpen bool = true
    var users int = 1000000

	
	fmt.Printf("Language: %s %.2f, Open: %t, Users: %d\n", name, version, isOpen, users)
}
