package main

import (
	"fmt"
	"slicesMaps/structs"
)

func main() {

	// Create some students
	s := structs.Student{Name: "Lars", Age: 35, Programme: "MSIT/MACS"}
	s2 := structs.Student{Name: "Ole", Age: 22, Programme: "BIDATA"}
	s3 := structs.Student{Name: "Anna", Age: 21, Programme: "BPROG"}

	// Prepare an array
	sArray := make([]structs.Student, 5)

	// Add students
	sArray[0] = s
	sArray[1] = s2
	sArray[2] = s3

	// Alternative approach to append student (extends array)
	sArray = append(sArray, s2)

	// Second array
	sArray2 := make([]structs.Student, 3)
	sArray2[0] = s
	sArray2[1] = s3

	// Appending second array to first one
	sArray2 = append(sArray, sArray2...)

	// Printing length (capacity) of array
	fmt.Println(len(sArray2))

	// Counted iteration
	for i := 0; i < len(sArray2); i++ {
		fmt.Print(sArray2[i])
	}

	x := 0
	// while pattern
	for x < len(sArray2) {
		fmt.Print(sArray2[x])
		x++
	}

	// "Ranging" over slice
	for k, v := range sArray2[2:] {
		fmt.Println(k, v)
	}

	// Maps
	sMap := make(map[string]structs.Student, 5)

	sMap["Lars"] = s
	sMap["Anna"] = s2

	// Iterating over map
	for k, v := range sMap {
		// Print keys (names) and values (student structs)
		fmt.Println("Name:", k, ", Student Info:", v)
	}

}
