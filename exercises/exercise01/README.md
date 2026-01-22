# Exercise 1: Imports and Packages

## Information:
One of Go's strengths is its rich standard library. You can import a package as follows (replacing `[package]` with the package name):

```go
// Import a single package
import [package]
```
```go
// Import multiple packages
import (
  [package]
  [package]  
)
```

A good 'go to' tool to keep in mind for the course to find packages is the [Go Package Database](https://pkg.go.dev/) (Hint: Might be beneficial to add this site to your bookmarks/favorites!)

## Task:
Import a format package to replace the `A` in the code of `main.go`, that will allow us to print formatted strings.
The TA's favorite number is `π`, and everytime you run the code they get a random number of problems.
Can you find one or more packages to import that are able to print the values of Pi and generate random numbers?

Challenge: Attempt to import packages so you can avoid deep sequential function calls i.e., avoid `[package].[package].[function()]` try to keep it at a `[package].[function()]`
