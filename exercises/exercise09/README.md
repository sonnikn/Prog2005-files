# Exercise 9: Structs

## Information
A [`struct`](https://go.dev/tour/moretypes/2) is a data structure that lets us group (related) data together. It consists of a set of variables, each we call a field. An example of the `struct` is as follows:

```go
package main

import "fmt"

type Person struct {
	FirstName string
	LastName string
}

func main() {
    // Instantiate a new object of type Person.
    Prof := Person{}

    // We can access its fields using the dot-operator.
    Prof.FirstName = "Christopher"
    Prof.LastName = "Frantz"

    // Lastly, we can print the Person object.
    fmt.Println(Prof)
}
```

By default, fields are initialised to their respective zero values, i.e. `""` for strings and `0` for integers. We can optionally assign values to fields with the following:

```go
package main

type Person struct {
	FirstName string
	LastName string
}

func main() {
    TA := Person{FirstName: "Thor"}
}
```

A `struct` can be composed by other `struct`s:
```go
type Book struct {
    Title     string
    Author   Author
    Languages []string
}

// Author represents the structure of an author.
type Author struct {
	Name      string
	BirthYear int
	DeathYear int
}
```


## Task:
Using concepts from exercises 1 through 9, we will write a slightly more sophisticated and interesting program.

At NTNU Gjøvik's library, the system to manage their books is offline. As a temporary solution, they have requested us to write a new service to keep record of their books inventory. They have the following functional requirements:

- The program must be a command-line application.
- The program keeps running in a loop, and only ends if a keyboard interrupt or an escape command (e.g. `exit` or `quit`) is sent.
- Currently, the program should only act as a searchable database of the library's books. For now, only the author can be looked up.

They requested the Orakel service for some technical requirements to help us getting started, and the following was provided:

- To keep the program running, it uses a while loop that only breaks if the `exit` or `quit` condition, or similar, is satisfied.
- On each iteration, the user can either enter that exit condition or the `search` keyword. This keyword will open a new menu where the user can search for an author. If the author exists, then their info and books' titles will be printed to console. If not, then the program will go back to the "main menu".

You can be creative with your solutions. This is an open ended task, so there is room for a variety of approaches. Additionally, you can hard code the authors (minimum 2) and the books (minimum 3 per author). We suggest the following limitations:
- Use standard libraries only
- You can include file I/O if you wish to do so. If not, then it's okay to hard code the authors and books.

As a starting template, we have provided some source code. Feel free to use or discard it.
