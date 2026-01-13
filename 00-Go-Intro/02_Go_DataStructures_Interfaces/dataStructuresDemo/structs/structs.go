package strs

import "fmt"

// Course struct
type Course struct {
	Code    string
	Title   string
	Credits int
}

// Print function on course prints all course details
func (c *Course) Print() {
	fmt.Println("Code: ", c.Code, "Title: ", c.Title, "Credits: ", c.Credits)
}

// Programme struct
type Programme struct {
	Name    string
	Level   string
	Courses []Course
}

// AddCourse Adds course to the programme this function is called on./*
func (p *Programme) AddCourse(course Course) {
	p.Courses = append(p.Courses, course)
}

// CountCredits returns sum of credits of all courses associated with programme./*
func (p *Programme) CountCredits() int {
	total := 0
	for _, course := range p.Courses {
		total += course.Credits
	}
	return total
}
