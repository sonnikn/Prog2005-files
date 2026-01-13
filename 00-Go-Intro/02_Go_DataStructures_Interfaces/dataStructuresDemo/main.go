package main

import (
	"dataStructuresDemo/structs"
	"fmt"
)

func main() {

	// Create courses
	course := strs.Course{Code: "PROG2005", Title: "Cloud Tech", Credits: 10}
	course2 := strs.Course{Code: "PROG2006", Title: "Adv. Prog.", Credits: 15}

	// Create study programme
	bit := strs.Programme{Name: "Informatics"}

	// Add courses
	bit.AddCourse(course)
	bit.AddCourse(course2)

	// Count total credits of courses in a given programme
	fmt.Println(bit.CountCredits())

}
