// multidimensional_arrays.go
// Learn how to work with 2D and higher dimensional arrays

package main

import "fmt"

func main() {
	// : Declare a 3x3 matrix (2D array) of integers
	// Hint: var name [rows][cols]type
	var matrix [3][3]int // Complete this declaration

	// : Initialize a 2x4 array with values
	// Hint: arrayName := [rows][cols]type{{row1}, {row2}}
	grades := [2][4]int{{80, 90, 75, 95}, {95, 85, 88, 92}} // Complete this initialization

	// : Access and modify elements in the matrix
	// Set matrix[1][1] to 5
	// Complete this assignment
	matrix[1][1] = 5 // Complete this assignment

	// : Print the matrix using nested loops
	fmt.Println("Matrix:")
	// Write nested loops to print the matrix
	for i := 0; i < len(matrix); i++ {
		for j := 0; j < len(matrix[i]); j++ {
			fmt.Printf("%d ", matrix[i][j])
		}
		fmt.Println()
	}

	// : Print the grades array using nested range loops
	fmt.Println("\nGrades:")
	// Write nested range loops to print the grades array
	for i := 0; i < len(grades); i++ {
		for j := 0; j < len(grades[i]); j++ {
			fmt.Printf("%d ", grades[i][j])
		}
		fmt.Println()
	}

	// : Calculate the sum of all elements in grades
	var totalSum int
	// Write nested loops to calculate sum of all elements in grades array
	for i := 0; i < len(grades); i++ {
		for j := 0; j < len(grades[i]); j++ {
			totalSum += grades[i][j]
		}
	}
	fmt.Println("Total sum of grades:", totalSum)

	// : Find the dimensions of the grades array
	rows := len(grades)    // Get number of rows
	cols := len(grades[0]) // Get number of columns (if rows > 0)
	fmt.Printf("Grades array dimensions: %dx%d\n", rows, cols)
}
