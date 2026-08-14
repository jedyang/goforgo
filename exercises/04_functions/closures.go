package main

import "fmt"

// : Define a function called 'makeCounter' that returns a function
// The returned function should have no parameters and return an int
// Use a closure to create a counter that increments each time it's called
// The counter should start at 0 and increment by 1 each call
func makeCounter() func() int {
	count := 0
	return func() int {
		count ++
		return count
	}
} 

// : Define a function called 'makeMultiplier' that takes an int parameter 'factor'
// It should return a function that takes an int and returns an int
// The returned function should multiply its input by the factor
func makeMultiplier(factor int) func(int) int {
	return func(input int) int {
		return factor * input
	}
} 


func main() {
	// : Create a counter using makeCounter
	var counter func() int = makeCounter()
	
	// : Call the counter 3 times and print each result
	r := counter()
	fmt.Println(r)
	r = counter()
	fmt.Println(r)
	
	r = counter()
	fmt.Println(r)

	// : Create another counter using makeCounter
	var counter2 func() int = makeCounter()
	
	// : Call the second counter 2 times and print each result
	// Note: each counter should maintain its own state
	r2 := counter2()
	fmt.Println(r2)
	r2 = counter2()
	fmt.Println(r2)
	
	// : Create a multiplier that multiplies by 3 using makeMultiplier
	var multiplier3 func(int) int = makeMultiplier(3)
	
	// : Use the multiplier on 5 and on 10, print the results
	m1 := multiplier3(5)
	fmt.Println(m1)
	m1 = multiplier3(10)
	fmt.Println(m1)

	
	// : Create a multiplier that multiplies by 7 using makeMultiplier
	var multiplier7 func(int) int = makeMultiplier(7)

	
	// : Use the second multiplier on 4 and on 6, print the results
	m2 := multiplier7(4)
	fmt.Println(m2)
	m2 = multiplier7(6)
	fmt.Println(m2)
}