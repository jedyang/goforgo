package main

import (
	"fmt"
)

func main() {
	numbers := []int{10, 20, 30, 40, 50}
	fruits := []string{"apple", "banana", "cherry"}
	message := "Hello"
	scores := map[string]int{"Alice": 95, "Bob": 87, "Charlie": 92}

	// Use range to iterate over numbers slice
	// Print both index and value: "Index 0: 10"
	for i, v := range numbers {
		fmt.Printf("Index %d: %d\n", i, v)
	}

	// Use range to iterate over fruits slice, but only use the values (ignore index)
	// Print: "Fruit: apple"
	for _, v := range fruits {
		fmt.Printf("Fruit: %s", v)
	}

	// Use range to iterate over fruits slice, but only use the index (ignore value)
	// Print: "Index: 0"

	for i, _ := range fruits {
		fmt.Printf("Index: %d", i)
	}

	// Use range to iterate over the message string
	// Print each character with its byte position: "Position 0: H"
	for i, c := range message {
		fmt.Printf("Position %d: %c", i, c)
	}

	// Use range to iterate over the scores map
	// Print: "Alice scored 95"
	for i, v := range scores {
		fmt.Printf("%s scored %d\n", i, v)
	}

	//  Use range to iterate over just the keys of scores map
	// Print: "Student: Alice"
	for i, _ := range scores {
		fmt.Printf("Student: %s\n", i)
	}

	// Use range to iterate over just the values of scores map
	// Print: "Score: 95"
	for _, v := range scores {
		fmt.Printf("Score %d\n", v)
	}

	// Create a channel and use range to iterate over it
	// Create: ch := make(chan int, 3)
	// Send values: ch <- 1, ch <- 2, ch <- 3, then close(ch)
	// Use range to receive: "Received: 1"

	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3
	close(ch)
	for i := range ch {
		fmt.Printf("Received: %d\n", i)
	}
}
