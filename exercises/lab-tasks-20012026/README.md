# Go basics

## What do I need to run a go project?
A go.mod file with the following content:

```go.mod
module example

go 1.25
```

A main.go file with the following content:

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello world!")
}
```

*That's it for the code itself*

Open a terminal in the directory where the go.mod and main.go files are located, 
and write the following to run the program:

`go run main.go`


## Where can I find go packages?
Navigate to this website: `https://pkg.go.dev/`.
Common packages include `net/http`, `log`, `context`, `fmt`, `json`, `errors`, `io`, `math`, amongst others.


## What coding practices should I follow?
There are no *answers* to this, but following industry standards set by `Google` or `Uber` might be beneficial.
You can find Googles styleguide here: `https://google.github.io/styleguide/go/best-practices`.

This guide discuss how to name things and other useful tips on how to always stay consistent when writing *Go* code.


## How should I structure my code?
Again, there are no correct answers to this, but try to keep the code modular and readable.
Don't leave *magic numbers* and other constants out in the open, extract them from the code to make it easier to both review and maintain.

Here is an example:
```go
// Not sure why you would ever want to do this, but this is a *bad* way of doing it
func MultiplyByTen(number int) int {
    return number * 10
}

const TEN = 10 // Move this constant to its own file (e.g. constant.go)

// This is the *good* way of dealing with magic numbers
func MultiplyByTen(number int) int {
    return number * TEN
}
```

Related functionality should remain close together. One example is structs and methods on said structs.
Having them in close proximity makes revisions and reviews easier.

Here is an example:
```go
package student

type Student struct {
    Name string
    Age int
}

func (s *Student) ChangeName(name string) {
    s.Name = name
}
```

Look at other go projects on `https://www.github.com` for inspiration on how to structure your projects.


## Tasks
Let's train some of these practice using some simple tasks.
When reading the task descriptions, try to make some smaller issues/sub-tasks to complete the different tasks.
If you are stuck and don't know what syntax to use, look at online resources (preferrably not an LLM, so your brain remains more active, and less in copy-paste mode).
These tasks are designed to be completed sequentially, i.e., Task 1, then Task 2, etc.
You can write all the code in one file (e.g., main.go).


### Task 1 - For-loop
Write a program that prints all the elements of a list. Run the program to see the results.

Help: You can copy the following code:
```go
myList := make([]int, 0)
myList = append(myList, 1, 2, 3, 4, 5)
```

Hint: `range`, did you remember the `go.mod`?


### Task 2 - Struct
Extend the previous task. The program needs to keep track of students from `NTNU`.
Each student has a name, age and a full-time/part-time flag (e.g. student does their studies full-time -> true).
Create a `struct` that can contain these elements.

Help:
```go
type NTNUStudent struct {}
```


### Task 3 - Formatting
The program needs to display students nicely in the terminal.
Change the list from task 1 to be able to store the `NTNUStudent` struct.
Inside the loop from task 1, use the `fmt` package to display each student nicely.
Run the program to see the results.

Hint: `fmt.Printf()`


### Task 4 - Interface
Not all students are affiliated with `NTNU`, some might come from `NMBU`.
The program needs an interface to work without knowing which type of student it works on.

Create a `Student` interface, and add a `String()` method.
The `NTNUStudent` needs to implement the `String()` method.
This method should format the contents of the struct nicely, and return a string.

Hint: `fmt.Sprintf()`

Help:
```go
type Student interface {
    String() string
}
```


### Task 5 - Multiple interface implementations
Create an `NMBUStudent` struct with an id (integer works fine) and courses (list of string).
The `NMBUStudent` needs to implement the method `String()`.

Modify the code from Task 3, so that the list can store the `Student` interface, 
and the loop uses the `String()` method of the students to print the student information.
Add multiple `NTNUStudent` and `NMBUStudent` instances to the list and run the program.
