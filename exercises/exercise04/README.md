# Exercise 4: Types, Variables, Short Declarations, and Constants

## Information:
In this exercise, we will discuss Golang's basic data types and provide a short introduction to variables and constants.

## Basic Types
The basic types in Golang are the following:
```go
bool

string

int  int8  int16  int32  int64
uint uint8 uint16 uint32 uint64 uintptr

byte // alias for uint8

rune // alias for int32
// represents a Unicode code point

float32 float64

complex64 complex128
```

Unhelpfully, the specification states that the `int`, `uint`, and `uintptr` are either 32 bits or 64-bits. In practise, they are usually 32 bits on 32-bit systems and 64 bits on 64-bit systems.

## vars and consts

Go supports both explicit type declarations and type inference. With this, there are a couple of ways to declare variables.
```go
// Country data
// ---------------------------

// No initial value. The default value is the zero value. For strings, this is:
// "". For ints: 0. For bools: false
var countryName string

// With initial value
var population int = 5600000

// With type inference
currency := "NOK"

// Multiple variables with explicit type (same type)
var capital, largestCounty string = "Oslo", "Innlandet" // (in area)

// Multiple variables with type inference (different types)
isMonarchy, policyRate := true, 0.04
```

The above example declares data about Norway with the `var` keyword. That means the their value can be changed. It does not mean the values are mutable, as strings by in Go are immutable. `const`s on the other hand are immutable, meaning their values cannot change. They are declared like `var`s, but we cannot use the `:=` operator.

For our use-case, the performance difference is negligible. To improve the code's readability, we can modify it as follow:

```go
// The country name will most likely not change
const countryName string = "Norway"

// Population fluctuates constantly
var population int = 5600000
```

## Scope and Visibility
Variables' lifetime can be determined by, but is not exclusively limited to, their scope. Suppose the following program:

```go
package main

import (
	"fmt"
	"strconv"
)

func getCountry() string {
	var countryName string = "Norway"
	var population int = 5600000

    // strconv.Itoa converts int to string
	return "Name: " + countryName + ". Population: " + strconv.Itoa(population)
}

func main() {
	fmt.Println(getCountry())

    fmt.Println(countryName) // will not compile
    fmt.Println(population)  // also will not compile
}
```

`countryName` and `population` lives in the scope of `getCountry()`. They cannot be accessed by `main()`. We can also declare visibility at the package scope. Go's approach to this is to use PascalCase for public variables and camelCase for private variables.

```go
// countries/countries.go
package countries

var CountryName string = "Norway" // accessible outside the package
var population int = 5600000      // inaccessible outside the package

// main.go
package main

import (
    "fmt"
    "exercise04/countries"
)

func main() {
    fmt.Println("Country name: " + countries.CountryName)
    fmt.Println("Population: " + countries.population)    // will not compile
}
```

## Task:
For this task, complete the following subtasks:

a) Declare one variable with an explicit type.

---

b) Declare one variable with type inference.

---

c) Declare multiple variables in one statment with expicit type.

---

d) Declare multiple variables in one statment with type inference.

---

e) Declare a `const` in the package scope, with and without initialization. Consider how we can determine their visibility to other packages.

---

f) In the `assign` function declare a variable using the short hand operation.

The `assign` function should take one of your variables as a parameter and then assign the `local` variable to your passed package level variable.

See what happens if the declared type in the function and the initialized type or defined type of your package level variables mismatch, you could also attempt to assign a variable value to the `const`.

Hint: `assign()` does not change variables passed by the caller, as Go defaults to  `pass-by-value`. To change the original value, the parameter is usually passed by reference. There are exceptions to this, like slices. More about this in exercise 8.