package main

import "fmt"

// : Define a function called 'sum' that takes a variadic parameter of integers
// The function should return the sum of all the numbers passed to it
// Use the syntax: func sum(numbers ...int) int

func sum(numbers ...int) int {
	total := 0
	for _, v := range numbers {
		total = total + v
	}
	return total
}

// : Define a function called 'printAll' that takes a variadic parameter of strings
// The function should print each string on a separate line with a number prefix
// Example output: "1: hello", "2: world"
func printAll(stritems ...string) {
	for i, v := range stritems {
		fmt.Println("%d: %s", i+1, v)
	}
}


func main() {
	// : Call sum with no arguments and print the result
	sum()
	
	// : Call sum with 1, 2, 3 and print the result
	sum(1,2,3)
	
	// : Call sum with 10, 20, 30, 40, 50 and print the result
	sum(10, 20,30,40,50)
	
	// : Create a slice of integers: []int{1, 2, 3, 4, 5}
	// Call sum with the slice using the spread operator (...) and print the result
	numbers := []int{1, 2, 3, 4, 5}
	sum(numbers...)
	
	// : Call printAll with "apple", "banana", "cherry"
	printAll("apple", "banana", "cherry")
}