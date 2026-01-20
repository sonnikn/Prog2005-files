# Exercise 2: Functions

## Information:
Fundamentally, the anatomy of Go functions is the following:
```go
//   function name   // return value
func sayHello()         string {
    // Function content
    return "Hello, world!"
}
```

There are some variations to this, e.g. methods.

Go supports anonymous functions. [Function literals](https://go.dev/ref/spec#Function_literals) represent such functions. You can visit the documentation to learn more about them. In essence, `sayHello()` can be as follow:

```go
sayHello := func() string { return "Hello, world!" }
```

### Parameters
Functions require explicit parameter types. In the following example, we modify `sayHello()` to have some parameters:

```go
//            // param 1 | param 2
func sayHello(name string, weather string) string {
    return "Hello, " + name + ". Today's weather is " + weather
}
```

When more than one parameter consecutively are the same type, we can shorten the code as follow:

```go
func sayHello(name, weather string) string {
    return "Hello, " + name + ". Today's weather is " + weather
}
```

For the sake of completion, the program is as follow:
```go
package main

import "fmt"

func sayHello(name string, weather string) string {
	return "Hello, " + name + ". Today's weather is " + weather
}

func main() {
	fmt.Println(sayHello("Ole", "sunny"))
}
```

## Task:
Complete `swap()` and `div()`: one to reverse the order of the input parameters and one to divide the numbers. We want the numbers to be decimals. (Take a look at the exercise 4's information for a tip on how to achieve this.)

What is the best way to print the result?
