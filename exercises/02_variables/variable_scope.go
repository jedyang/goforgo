package main

import "fmt"

// : Declare a package-level variable called globalMessage with value "Global"

var globalMessage string = "Global"

func main() {
	// : Declare a local variable called localMessage with value "Local"
	var localMessage string = "Local"

	// This will create a new scope
	if true {
		// : Declare a block-scoped variable called blockMessage with value "Block"
		var blockMessage string = "Block"
		fmt.Printf("%s %s %s\n", globalMessage, localMessage, blockMessage)
	}

	// blockMessage is not accessible here
	fmt.Printf("%s %s\n", globalMessage, localMessage)
}
