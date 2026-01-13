package _func

import "fmt"

// AllElementsSame checks if all elements in a slice are the same.
func AllElementsSame[T comparable](arr []T) bool {
	if len(arr) == 0 {
		return true // An empty slice can be considered to have all elements "the same"
	}

	first := arr[0]
	// Start from the second element (index 1)
	for i := 1; i < len(arr); i++ {
		if arr[i] != first {
			return false // Mismatch found, not all elements are the same
		}
	}

	return true // All elements matched the first one
}

// PrintBoard takes a 2d array and prints it in a pretty format
func PrintBoard[T comparable](board [][]T) {
	// Iterate over each element in the board
	for _, innerSlice := range board {
		// Iterate over each element in the current inner slice
		for _, value := range innerSlice {
			// print the value of the cell as string with whitespace
			fmt.Printf("%s ", value)
		}
		// After each Row add a new line
		fmt.Println()
	}
}
