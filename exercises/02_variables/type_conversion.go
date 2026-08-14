package main

import (
	"fmt"
	"strconv"
)

func main() {
	// These variables have different types
	var number int = 42
	var pi float64 = 3.14159
	var message string = "123"

	// : Convert number to float64 and assign to floatNumber
	var floatNumber float64 = float64(number)

	// : Convert pi to int and assign to intPi
	var intPi int = int(pi)

	// : Convert message to an actual number using strconv.Atoi() and assign to convertedNumber
	var convertedNumber int = 0
	var err error = nil
	convertedNumber, err = strconv.Atoi(message)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Float: %.2f, Int: %d, Converted: %d\n", floatNumber, intPi, convertedNumber)
}
