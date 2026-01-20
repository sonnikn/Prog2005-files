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
<!-- TODO Khai: Write a better task description -->
Within the `internal/util/struct` folder add a file and name it `struct.go`.
Here you layout and make a nested struct of an object of your choosing, (Cars, Makeup, Books, Comics)
but try to plan out what information you want, and how you nest it.<br>
See book example above.

Then within `internal/func` create a new file `exercise-9.go` here you import the structs, and attempt to work out how to add all the desired information for a struct into your object.
