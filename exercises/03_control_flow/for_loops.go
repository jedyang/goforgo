package main

import "fmt"

func main() {
	// : Write a basic for loop that prints numbers from 1 to 5
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}

	// : Write a for loop that prints even numbers from 2 to 10
	for i := 2; i <= 10; i += 2 {
		fmt.Println(i)
	}

	// : Write a while-style for loop that counts down from 5 to 1
	i := 5
	for i > 0 {
		fmt.Println(i)
		i--
	}

	// : Write an infinite for loop that breaks when i reaches 3
	for i := 0; ; i++ {
		fmt.Println(i)
		if i == 3 {
			break
		}
	}

	// : Write a for loop that prints numbers 1 to 10 but skips 5
	for i := 1; i <= 10; i++ {
		if i == 5 {
			continue
		}
		fmt.Println(i)
	}

	// : Write nested for loops to print a 3x3 multiplication table
	// Outer loop: i from 1 to 3, inner loop: j from 1 to 3
	// Print: fmt.Printf("%d x %d = %d\n", i, j, i*j)

	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			fmt.Printf("%d x %d = %d\n", i, j, i*j)
		}
	}
}
